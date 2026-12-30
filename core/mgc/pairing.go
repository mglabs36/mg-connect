package mgc

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Kodla eşleştirme:
//   A -> B  pair.req    {commit = SHA256(nA | idA | idB)}
//   B -> A  pair.nonce  {nB}
//   A -> B  pair.reveal {nA}
//   İki taraf da SHA256(idA | idB | nA | nB) değerinden 6 haneli kodu gösterir, iki kullanıcı da onaylar.
// Taahhüt sayesinde araya giren biri kodu tutturmak için önceden anahtar deneyemez; tek şansı milyonda birdir.

type pairing struct {
	initiator bool
	commit    []byte
	nA, nB    []byte
	mine      bool // biz onayladık
	theirs    bool // karşı taraf onayladı
	qr        bool
	prompt    *Prompt
	timer     *time.Timer
}

const pairTimeout = 90 * time.Second

func digest(tag string, parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range append([][]byte{[]byte(tag)}, parts...) {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(p)))
		h.Write(n[:])
		h.Write(p)
	}
	return h.Sum(nil)
}

func sas(idA, idB string, nA, nB []byte) string {
	h := digest("mgc-sas1", []byte(idA), []byte(idB), nA, nB)
	return fmt.Sprintf("%06d", binary.BigEndian.Uint64(h)%1000000)
}

func nonce() []byte { b := make([]byte, 32); rand.Read(b); return b }

type pairData struct {
	Commit []byte `json:"commit,omitempty"`
	Nonce  []byte `json:"nonce,omitempty"`
	Mac    []byte `json:"mac,omitempty"`
}

func (c *Core) startPairTimerL(k *conn) {
	p := k.pair
	p.timer = time.AfterFunc(pairTimeout, func() {
		c.mu.Lock()
		if k.pair == p {
			c.endPairL(k, "Eşleştirme süresi doldu")
			k.send(Msg{T: "pair.cancel"})
		}
		c.mu.Unlock()
	})
}

// endPairL süren eşleştirmeyi iptal eder.
func (c *Core) endPairL(k *conn, why string) {
	p := k.pair
	if p == nil {
		return
	}
	k.pair = nil
	if p.timer != nil {
		p.timer.Stop()
	}
	if p.prompt != nil {
		c.dropPromptL(p.prompt)
	}
	if why != "" {
		c.emit(map[string]any{"type": "pair.failed", "device": k.id, "name": k.hello.Name, "text": why})
	}
	c.touch()
}

func (c *Core) pairStart(id string) error {
	c.mu.Lock()
	if c.d.Peers[id] != nil {
		c.mu.Unlock()
		return errors.New("bu cihaz zaten eşleşmiş")
	}
	k, f := c.conns[id], c.seen[id]
	c.mu.Unlock()
	if k == nil {
		if f == nil {
			return errors.New("cihaz bulunamadı")
		}
		if _, err := c.dial(net.JoinHostPort(f.host, itoa(f.port)), id); err != nil {
			return fmt.Errorf("cihaza ulaşılamadı: %w", err)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if k = c.conns[id]; k == nil {
		return errOffline
	}
	if k.pair != nil {
		return errors.New("eşleştirme zaten sürüyor")
	}
	k.pair = &pairing{initiator: true, nA: nonce()}
	c.startPairTimerL(k)
	k.send(newMsg("pair.req", "", pairData{Commit: digest("mgc-commit1", k.pair.nA, []byte(c.idn.id), []byte(id))}))
	return nil
}

func (c *Core) pairMsg(k *conn, m Msg) {
	var d pairData
	if m.D != nil && json.Unmarshal(m.D, &d) != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conns[k.id] != k || c.d.Peers[k.id] != nil {
		return
	}
	p := k.pair
	bad := func() { c.endPairL(k, "Eşleştirme doğrulanamadı"); k.send(Msg{T: "pair.cancel"}) }
	switch m.T {
	case "pair.req", "pair.qr":
		now := time.Now()
		for a, t := range c.pairBlock {
			if now.After(t) {
				delete(c.pairBlock, a)
			}
		}
		// Aynı anda tek istek; reddedilen adres bir süre yeniden soramaz
		busy := !c.pairBlock[k.host()].IsZero()
		for _, x := range c.conns {
			if x.pair != nil {
				busy = true
			}
		}
		if busy {
			k.send(Msg{T: "pair.cancel"})
			return
		}
		if m.T == "pair.req" {
			if len(d.Commit) != 32 {
				return
			}
			k.pair = &pairing{commit: d.Commit, nB: nonce()}
			c.startPairTimerL(k)
			k.send(newMsg("pair.nonce", "", pairData{Nonce: k.pair.nB}))
			return
		}
		q := c.qr
		if q == nil || now.After(q.until) || !hmac.Equal(d.Mac, qrMac(q.secret, k.id, c.idn.id)) {
			if q != nil {
				if q.tries++; q.tries >= 5 {
					c.qr = nil
				}
			}
			k.send(Msg{T: "pair.cancel"})
			return
		}
		c.qr = nil // tek kullanımlık
		k.pair = &pairing{qr: true, theirs: true}
		c.startPairTimerL(k)
		c.pairPromptL(k, "")
	case "pair.nonce":
		if p == nil || !p.initiator || p.qr || p.nB != nil || len(d.Nonce) != 32 {
			return
		}
		p.nB = d.Nonce
		k.send(newMsg("pair.reveal", "", pairData{Nonce: p.nA}))
		c.pairPromptL(k, sas(c.idn.id, k.id, p.nA, p.nB))
	case "pair.reveal":
		if p == nil || p.initiator || p.qr || p.nA != nil {
			return
		}
		if len(d.Nonce) != 32 || subtle.ConstantTimeCompare(digest("mgc-commit1", d.Nonce, []byte(k.id), []byte(c.idn.id)), p.commit) != 1 {
			bad()
			return
		}
		p.nA = d.Nonce
		c.pairPromptL(k, sas(k.id, c.idn.id, p.nA, p.nB))
	case "pair.confirm":
		if p == nil || p.prompt == nil && !(p.qr && p.initiator) {
			return
		}
		p.theirs = true
		c.finishPairL(k)
	case "pair.cancel":
		c.endPairL(k, "Karşı cihaz eşleştirmeyi kabul etmedi")
	}
}

func (c *Core) pairPromptL(k *conn, code string) {
	p := k.pair
	pr := &Prompt{Kind: "pair", Device: k.id, Name: k.hello.Name, OS: k.hello.OS, Code: code}
	pr.answer = func(a Answer) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if k.pair != p {
			return
		}
		if !a.OK {
			if !p.initiator {
				c.pairBlock[k.host()] = time.Now().Add(20 * time.Second)
			}
			k.send(Msg{T: "pair.cancel"})
			c.endPairL(k, "")
			return
		}
		p.mine, pr.Waiting = true, true
		k.send(Msg{T: "pair.confirm"})
		c.touch()
		c.finishPairL(k)
	}
	p.prompt = pr
	c.addPromptL(pr)
}

func (c *Core) finishPairL(k *conn) {
	p := k.pair
	if p == nil || !p.mine || !p.theirs {
		return
	}
	k.pair = nil
	p.timer.Stop()
	if p.prompt != nil {
		c.dropPromptL(p.prompt)
	}
	now := time.Now().Unix()
	c.d.Peers[k.id] = &Peer{ID: k.id, Name: k.hello.Name, OS: k.hello.OS, Model: k.hello.Model, Caps: k.hello.Caps, Perms: defaultPerms(),
		Rules: Rules{Exts: []string{}}, Addrs: []string{net.JoinHostPort(k.host(), itoa(k.hello.Port))}, PairedAt: now, LastSeen: now}
	if k.counted {
		c.unpairedN--
		k.counted = false
	}
	c.logL(k.id, "paired", "")
	c.touch()
	c.emit(map[string]any{"type": "paired", "device": k.id, "name": k.hello.Name})
	c.bg(func() {
		c.saveNow()
		c.sendPerms(k.id)
		c.pollInfo(k)
	})
}

// unpairL güveni kaldırır ve bağlantıyı kapatır.
func (c *Core) unpairL(id, why string) {
	p := c.d.Peers[id]
	if p == nil {
		return
	}
	c.logL(id, "unpaired", why)
	delete(c.d.Peers, id)
	delete(c.retry, id)
	delete(c.syncs, id)
	for _, t := range c.transfers {
		if t.Device == id && !t.final() {
			c.endTransferL(t, "cancelled", "Eşleştirme kaldırıldı")
		}
	}
	if k := c.conns[id]; k != nil {
		k.close()
	}
	c.touch()
	c.save()
	if why != "" {
		c.emit(map[string]any{"type": "unpaired", "device": id, "name": p.Name, "text": why})
	}
}

func (c *Core) unpair(id string) {
	k := c.sendTo(id, Msg{T: "unpair"})
	if k {
		time.Sleep(150 * time.Millisecond) // haber karşıya ulaşsın
	}
	c.mu.Lock()
	c.unpairL(id, "")
	c.mu.Unlock()
	c.saveNow()
}

// ---- QR ile eşleştirme ----
// QR, gösteren cihazın kimliğini ve tek kullanımlık bir sırrı taşır. Okuyan taraf kimliği TLS'te doğrular,
// sırrı bildiğini HMAC ile kanıtlar. Gösteren tarafta yine de kullanıcı onayı istenir.

type qrOffer struct {
	secret []byte
	until  time.Time
	tries  int
}

func qrMac(secret []byte, scanner, shower string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("mgc-qr1|" + scanner + "|" + shower))
	return m.Sum(nil)
}

func (c *Core) qrShow() (map[string]any, error) {
	s := make([]byte, 16)
	rand.Read(s)
	addrs := c.localAddrs()
	if len(addrs) == 0 {
		return nil, errors.New("yerel ağ bağlantısı yok")
	}
	if len(addrs) > 3 {
		addrs = addrs[:3]
	}
	c.mu.Lock()
	c.qr = &qrOffer{secret: s, until: time.Now().Add(3 * time.Minute)}
	c.mu.Unlock()
	c.touch()
	u := "mgconnect://pair?v=1&i=" + c.idn.id + "&s=" + b32.EncodeToString(s) + "&p=" + itoa(c.port) + "&h=" + strings.Join(addrs, ",")
	m, err := qrEncode([]byte(u))
	if err != nil {
		return nil, err
	}
	return map[string]any{"url": u, "size": len(m), "rows": qrRows(m), "seconds": 180}, nil
}

func (c *Core) qrScan(raw string) error {
	bad := errors.New("bu bir MG Connect kodu değil")
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "mgconnect" || u.Host != "pair" {
		return bad
	}
	q := u.Query()
	id := q.Get("i")
	secret, err := b32.DecodeString(q.Get("s"))
	port, err2 := strconv.Atoi(q.Get("p"))
	hosts := strings.Split(q.Get("h"), ",")
	if err != nil || err2 != nil || !validID(id) || len(secret) != 16 || port < 1 || port > 65535 || len(hosts) > 5 || q.Get("v") != "1" {
		return bad
	}
	if id == c.idn.id {
		return errors.New("bu kod bu cihaza ait")
	}
	c.mu.Lock()
	paired := c.d.Peers[id] != nil
	if f := c.seen[id]; f != nil {
		hosts = append(hosts, f.host)
	}
	c.mu.Unlock()
	if paired {
		return errors.New("bu cihaz zaten eşleşmiş")
	}
	last := errors.New("cihaza ulaşılamadı. İki cihaz da aynı Wi-Fi ağında mı?")
	for _, h := range hosts {
		a, err := netip.ParseAddr(h)
		if err != nil || !lanIP(a) {
			continue
		}
		if _, err = c.dial(net.JoinHostPort(h, itoa(port)), id); err != nil {
			continue
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		k := c.conns[id]
		if k == nil {
			return errOffline
		}
		if k.pair != nil {
			c.endPairL(k, "")
		}
		k.pair = &pairing{initiator: true, qr: true, mine: true}
		c.startPairTimerL(k)
		k.send(newMsg("pair.qr", "", pairData{Mac: qrMac(secret, c.idn.id, id)}))
		return nil
	}
	return last
}
