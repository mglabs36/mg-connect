package mgc

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"sync"
	"time"
)

func itoa(i int) string { return strconv.Itoa(i) }

type Hello struct {
	Name   string   `json:"name"`
	OS     string   `json:"os"`
	Model  string   `json:"model"`
	Ver    string   `json:"ver"`
	Caps   []string `json:"caps"`
	Port   int      `json:"port"`
	Paired bool     `json:"paired"`
}

// İlk çerçeve bağlantının ne için açıldığını söyler
type first struct {
	K     string `json:"k"` // ctl ya da data
	Hello *Hello `json:"hello,omitempty"`
	Kind  string `json:"kind,omitempty"` // file, speed, cam
	ID    string `json:"id,omitempty"`
}

type conn struct {
	c       *Core
	id      string
	tc      *tls.Conn
	dialer  bool // bağlantıyı biz açtık
	since   time.Time
	out     chan Msg
	done    chan struct{}
	once    sync.Once
	hello   Hello
	rtt     float64
	granted map[string]bool
	info    json.RawMessage
	pair    *pairing
	nMsg    int
	counted bool // eşleşmemiş bağlantı kotasında sayıldı
	pingAt  time.Time
}

func (k *conn) addr() string { return k.tc.RemoteAddr().String() }
func (k *conn) host() string { h, _, _ := net.SplitHostPort(k.addr()); return h }
func (k *conn) close()       { k.once.Do(func() { close(k.done); k.tc.Close() }) }

func (k *conn) send(m Msg) bool {
	select {
	case <-k.done:
		return false
	default:
	}
	select {
	case k.out <- m:
		return true
	case <-k.done:
		return false
	default:
		k.close() // karşı taraf okumuyor
		return false
	}
}

func (c *Core) sendTo(dev string, m Msg) bool {
	c.mu.Lock()
	k := c.conns[dev]
	c.mu.Unlock()
	return k != nil && k.send(m)
}

func (c *Core) helloFor(id string) *Hello {
	c.mu.Lock()
	defer c.mu.Unlock()
	return &Hello{Name: c.d.Settings.Name, OS: c.cfg.OS, Model: c.cfg.Model, Ver: Version, Caps: c.cfg.Caps, Port: c.port, Paired: c.d.Peers[id] != nil}
}

func (h *Hello) clean() {
	h.Name, h.OS, h.Model, h.Ver = cleanLabel(h.Name, 40), cleanLabel(h.OS, 12), cleanLabel(h.Model, 60), cleanLabel(h.Ver, 20)
	if h.Name == "" {
		h.Name = "Adsız cihaz"
	}
	if len(h.Caps) > 40 {
		h.Caps = h.Caps[:40]
	}
	caps := make([]string, 0, len(h.Caps))
	for _, s := range h.Caps {
		caps = append(caps, cleanLabel(s, 24))
	}
	h.Caps = caps
	if h.Port < 1 || h.Port > 65535 {
		h.Port = DefaultPort
	}
}

// ---- gelen bağlantılar ----

func (c *Core) acceptLoop() {
	for c.ctx.Err() == nil {
		c.mu.Lock()
		ln := c.ln
		c.mu.Unlock()
		n, err := ln.Accept()
		if err != nil {
			if c.ctx.Err() != nil {
				return
			}
			time.Sleep(300 * time.Millisecond)
			c.mu.Lock()
			same := c.ln == ln
			c.mu.Unlock()
			if same { // iOS uyuttuğu uygulamanın dinleyicisini kapatır
				c.relisten()
			}
			continue
		}
		select {
		case c.inbound <- struct{}{}:
		default:
			n.Close() // aynı anda çok fazla kimliği belirsiz bağlantı
			continue
		}
		c.bg(func() { c.inboundConn(n) })
	}
}

// relisten dinleyiciyi aynı kapıda yeniden açar.
func (c *Core) relisten() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx.Err() != nil {
		return
	}
	addr := c.ln.Addr().String()
	c.ln.Close()
	if l, err := net.Listen("tcp", addr); err == nil {
		c.ln = l
	}
}

func tune(n net.Conn) {
	if t, ok := n.(*net.TCPConn); ok {
		t.SetNoDelay(true)
	}
}

func (c *Core) inboundConn(n net.Conn) {
	release := sync.OnceFunc(func() { <-c.inbound })
	defer release()
	tune(n)
	tc := tls.Server(n, c.idn.tlsConfig(""))
	tc.SetDeadline(time.Now().Add(10 * time.Second))
	if tc.HandshakeContext(c.ctx) != nil {
		n.Close()
		return
	}
	id, err := peerID(tc.ConnectionState())
	var f first
	if err != nil || readFrame(tc, maxMsgUnpaired, &f) != nil {
		tc.Close()
		return
	}
	switch f.K {
	case "ctl":
		if f.Hello == nil || writeFrame(tc, c.helloFor(id)) != nil {
			tc.Close()
			return
		}
		tc.SetDeadline(time.Time{})
		release()
		c.runConn(&conn{c: c, id: id, tc: tc, hello: *f.Hello})
	case "data":
		c.mu.Lock()
		ok := c.d.Peers[id] != nil && c.conns[id] != nil && len(f.ID) <= 64 && len(f.Kind) <= 16
		w := c.waiters[id+f.Kind+f.ID]
		delete(c.waiters, id+f.Kind+f.ID)
		c.mu.Unlock()
		if !ok {
			tc.Close()
			return
		}
		tc.SetDeadline(time.Time{})
		release()
		if w != nil {
			w <- tc
			return
		}
		c.serveData(id, f.Kind, f.ID, tc)
	default:
		tc.Close()
	}
}

// ---- giden bağlantılar ----

func (c *Core) rawDial(addr, expect string, f first) (*tls.Conn, error) {
	d := net.Dialer{Timeout: 6 * time.Second}
	n, err := d.DialContext(c.ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	tune(n)
	tc := tls.Client(n, c.idn.tlsConfig(expect))
	tc.SetDeadline(time.Now().Add(10 * time.Second))
	if err := tc.HandshakeContext(c.ctx); err != nil {
		n.Close()
		return nil, err
	}
	if err := writeFrame(tc, f); err != nil {
		tc.Close()
		return nil, err
	}
	return tc, nil
}

// dial denetim bağlantısı kurar ve karşı cihazın kimliğini döndürür.
func (c *Core) dial(addr, expect string) (string, error) {
	c.mu.Lock()
	if expect != "" {
		if c.conns[expect] != nil {
			c.mu.Unlock()
			return expect, nil
		}
		if c.dialing[expect] {
			c.mu.Unlock()
			return "", errors.New("zaten bağlanılıyor")
		}
		c.dialing[expect] = true
	}
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.dialing, expect); c.mu.Unlock() }()
	tc, err := c.rawDial(addr, expect, first{K: "ctl", Hello: c.helloFor(expect)})
	if err != nil {
		return "", err
	}
	var h Hello
	if err := readFrame(tc, maxMsgUnpaired, &h); err != nil {
		tc.Close()
		return "", err
	}
	id, err := peerID(tc.ConnectionState())
	if err != nil {
		tc.Close()
		return "", err
	}
	tc.SetDeadline(time.Time{})
	k := &conn{c: c, id: id, tc: tc, dialer: true, hello: h}
	ready := make(chan bool, 1)
	c.bg(func() { c.runConnReady(k, ready) })
	if !<-ready {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.conns[id] != nil {
			return id, nil
		}
		return "", errors.New("bağlantı kurulamadı")
	}
	return id, nil
}

// ---- bağlantının ömrü ----

func (c *Core) runConn(k *conn) { c.runConnReady(k, make(chan bool, 1)) }

func (c *Core) runConnReady(k *conn, ready chan bool) {
	k.hello.clean()
	k.since, k.out, k.done, k.granted = time.Now(), make(chan Msg, 512), make(chan struct{}), map[string]bool{}
	if !c.register(k) {
		k.close()
		ready <- false
		return
	}
	ready <- true
	c.bg(func() { c.writeLoop(k) })
	c.connected(k)
	c.readLoop(k)
	k.close()
	c.unregister(k)
}

func (c *Core) register(k *conn) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx.Err() != nil {
		return false
	}
	p := c.d.Peers[k.id]
	if p == nil && c.conns[k.id] == nil && c.unpairedN >= 6 {
		return false
	}
	if old := c.conns[k.id]; old != nil {
		// İki cihaz aynı anda birbirini aradıysa ikisi de aynı bağlantıyı seçmeli: kimliği küçük olanın açtığı kalır.
		// Eski bağlantı bir süredir duruyorsa karşı taraf onu kaybetmiş demektir, yenisi geçer.
		if time.Since(old.since) < 10*time.Second && old.dialer != k.dialer && k.dialer != (c.idn.id < k.id) {
			return false
		}
		old.close()
		c.removeL(old)
	}
	c.conns[k.id] = k
	if p == nil {
		c.unpairedN++
		k.counted = true
	} else {
		p.Name, p.OS, p.Model, p.Caps, p.LastSeen = k.hello.Name, k.hello.OS, k.hello.Model, k.hello.Caps, time.Now().Unix()
		a := net.JoinHostPort(k.host(), itoa(k.hello.Port))
		l := []string{a}
		for _, x := range p.Addrs {
			if x != a && len(l) < 4 {
				l = append(l, x)
			}
		}
		p.Addrs = l
		c.logL(k.id, "connected", "")
	}
	delete(c.retry, k.id)
	c.touch()
	return true
}

func (c *Core) removeL(k *conn) {
	if c.conns[k.id] != k {
		return
	}
	delete(c.conns, k.id)
	if k.counted {
		c.unpairedN--
		k.counted = false
	}
	if c.d.Peers[k.id] != nil {
		c.d.Peers[k.id].LastSeen = time.Now().Unix()
		c.logL(k.id, "disconnected", "")
		// İki cihaz aynı anda aramasın diye kimliği büyük olan biraz bekler
		w := 300 * time.Millisecond
		if c.idn.id > k.id {
			w = 1500 * time.Millisecond
		}
		c.retry[k.id] = &retryState{next: time.Now().Add(w), delay: time.Second}
		c.lostAt = time.Now()
		c.pokeL()
	}
	if k.pair != nil {
		c.endPairL(k, "Bağlantı kesildi")
	}
	c.touch()
}

func (c *Core) unregister(k *conn) {
	c.mu.Lock()
	was := c.conns[k.id] == k
	c.removeL(k)
	c.mu.Unlock()
	if was {
		c.connLost(k.id)
	}
}

func (c *Core) connected(k *conn) {
	c.mu.Lock()
	p := c.d.Peers[k.id]
	if p != nil && !k.hello.Paired && k.dialer {
		// Karşı cihaz eşleştirmeyi kaldırmış
		c.unpairL(k.id, "Karşı cihaz eşleştirmeyi kaldırmış")
		p = nil
	}
	c.mu.Unlock()
	if p != nil {
		c.sendPerms(k.id)
		c.resumeTransfers(k.id)
		c.bg(func() { c.pollInfo(k) })
		c.syncOnConnect(k.id)
	}
}

func (c *Core) writeLoop(k *conn) {
	defer k.close()
	last := time.Now()
	for {
		var m Msg
		tick := time.NewTimer(time.Until(last.Add(c.pingGap())))
		select {
		case <-k.done:
			tick.Stop()
			return
		case m = <-k.out:
			tick.Stop()
		case <-tick.C:
			c.mu.Lock()
			unp := c.d.Peers[k.id] == nil && k.pair == nil && time.Since(k.since) > 2*time.Minute
			k.pingAt = time.Now()
			c.mu.Unlock()
			if unp {
				return // eşleşmeyen cihaz bağlantıyı boşuna tutmasın
			}
			m = Msg{T: "ping"}
		}
		if m.T == "ping" {
			last = time.Now()
		}
		k.tc.SetWriteDeadline(time.Now().Add(15 * time.Second))
		if writeFrame(k.tc, m) != nil {
			return
		}
	}
}

func (c *Core) readLoop(k *conn) {
	for {
		k.tc.SetReadDeadline(time.Now().Add(c.silence()))
		// Eşleşme durumu mesaj beklerken değişebilir, bu yüzden başlık geldikten sonra bakılır
		paired := false
		var m Msg
		if readFrameF(k.tc, func() uint32 {
			c.mu.Lock()
			defer c.mu.Unlock()
			if paired = c.d.Peers[k.id] != nil; paired {
				return maxMsgPaired
			}
			return maxMsgUnpaired
		}, &m) != nil {
			return
		}
		switch m.T {
		case "ping":
			k.send(Msg{T: "pong"})
			continue
		case "pong":
			c.mu.Lock()
			if !k.pingAt.IsZero() {
				k.rtt = float64(time.Since(k.pingAt).Microseconds()) / 1000
			}
			quiet := c.quiet
			c.mu.Unlock()
			if !quiet {
				c.touch()
			}
			continue
		}
		if len(m.T) > 5 && m.T[:5] == "pair." {
			if k.nMsg++; k.nMsg > 40 {
				return
			}
			c.pairMsg(k, m)
			continue
		}
		if !paired {
			// Eşleşmemiş cihazın eşleşme dışında söyleyebileceği bir şey yok
			if k.nMsg++; k.nMsg > 40 {
				return
			}
			continue
		}
		c.handle(k, m)
	}
}

// ---- veri bağlantısı ----

// dataConn dosya, hız testi ve kamera için ayrı bağlantı açar. Bağlantıyı her zaman denetim bağlantısını
// açmış olan taraf kurar: o yön güvenlik duvarından zaten geçmiştir.
func (c *Core) dataConn(dev, kind, id string) (net.Conn, error) {
	c.mu.Lock()
	k := c.conns[dev]
	if k == nil || c.d.Peers[dev] == nil {
		c.mu.Unlock()
		return nil, errOffline
	}
	if k.dialer {
		addr := k.addr()
		c.mu.Unlock()
		tc, err := c.rawDial(addr, dev, first{K: "data", Kind: kind, ID: id})
		if err != nil {
			return nil, err
		}
		tc.SetDeadline(time.Time{})
		return tc, nil
	}
	w := make(chan net.Conn, 1)
	key := dev + kind + id
	c.waiters[key] = w
	c.mu.Unlock()
	k.send(newMsg("dial", id, map[string]string{"kind": kind}))
	select {
	case n := <-w:
		return n, nil
	case <-time.After(12 * time.Second):
	case <-k.done:
	case <-c.ctx.Done():
	}
	c.mu.Lock()
	delete(c.waiters, key)
	c.mu.Unlock()
	select {
	case n := <-w:
		return n, nil
	default:
		return nil, errors.New("veri bağlantısı kurulamadı")
	}
}

var errOffline = errors.New("cihaz bağlı değil")

func (c *Core) serveData(dev, kind, id string, n net.Conn) {
	switch kind {
	case "file":
		c.serveFile(dev, id, n)
	case "speed":
		c.serveSpeed(n)
	case "cam":
		c.serveStream(dev, id, n)
	}
	n.Close()
}

func (c *Core) onDial(k *conn, m Msg) {
	var d struct{ Kind string }
	if json.Unmarshal(m.D, &d) != nil || !k.dialer || len(m.I) > 64 || len(d.Kind) > 16 {
		return
	}
	c.bg(func() {
		if n, err := c.rawDial(k.addr(), k.id, first{K: "data", Kind: d.Kind, ID: m.I}); err == nil {
			n.SetDeadline(time.Time{})
			c.serveData(k.id, d.Kind, m.I, n)
		}
	})
}
