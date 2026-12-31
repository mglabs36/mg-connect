package mgc

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

func (c *Core) handle(k *conn, m Msg) {
	switch m.T {
	case "offer":
		c.onOffer(k, m)
	case "offer.ok", "offer.no", "t.pause", "t.resume", "t.cancel", "t.fail":
		c.transferMsg(k, m)
	case "dial":
		c.onDial(k, m)
	case "unpair":
		c.mu.Lock()
		c.unpairL(k.id, "Karşı cihaz eşleştirmeyi kaldırdı")
		c.mu.Unlock()
	case "perms":
		var g map[string]bool
		if json.Unmarshal(m.D, &g) == nil && len(g) <= 64 {
			c.mu.Lock()
			k.granted = g
			c.mu.Unlock()
			c.touch()
		}
	case "clip":
		c.onClip(k, m)
	case "text":
		var d struct{ Text string }
		if json.Unmarshal(m.D, &d) == nil && len(d.Text) <= maxText && d.Text != "" && c.allowed(k.id, PermText) {
			c.emit(map[string]any{"type": "text", "device": k.id, "name": k.hello.Name, "text": d.Text})
			c.mu.Lock()
			c.logL(k.id, "text", "")
			c.mu.Unlock()
		}
	case "notif", "notif.gone":
		var d map[string]any
		if json.Unmarshal(m.D, &d) == nil && c.allowed(k.id, PermNotif) {
			o := map[string]any{"type": m.T, "device": k.id, "peer": k.hello.Name}
			for _, f := range []string{"key", "app", "pkg", "title", "text"} {
				s, _ := d[f].(string)
				o[f] = cleanLabel(strings.ReplaceAll(s, "\n", " "), 1000)
			}
			c.emit(o)
		}
	case "req":
		c.onRequest(k, m)
	case "res":
		c.mu.Lock()
		w := c.calls[k.id+m.I]
		delete(c.calls, k.id+m.I)
		c.mu.Unlock()
		if w != nil {
			w <- m
		}
	case "sync.index":
		c.bg(func() { c.onSyncIndex(k, m) })
	case "sync.pull":
		c.bg(func() { c.onSyncPull(k, m) })
	}
}

func (c *Core) sendPerms(dev string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.d.Peers[dev]; p != nil {
		c.sendTo2L(dev, newMsg("perms", "", p.Perms))
	}
}

func (c *Core) setPerm(dev string, set map[string]bool) error {
	c.mu.Lock()
	p := c.d.Peers[dev]
	if p == nil {
		c.mu.Unlock()
		return errors.New("cihaz eşleşmemiş")
	}
	for k, v := range set {
		if _, ok := p.Perms[k]; ok {
			p.Perms[k] = v
		}
	}
	c.mu.Unlock()
	c.save()
	c.touch()
	c.sendPerms(dev)
	if set[PermSync] {
		c.syncOnConnect(dev)
	}
	return nil
}

// ---- pano ----

const (
	maxClip = 256 << 10
	maxText = 256 << 10
)

// clipLocal bu cihazda kopyalanan metni açık olan cihazlara yollar. Ağdan yeni gelen metin geri gönderilmez.
func (c *Core) clipLocal(text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if text == "" || len(text) > maxClip || text == c.lastClip {
		return
	}
	c.lastClip = text
	for id := range c.conns {
		if c.allowedL(id, PermClipboard) {
			c.sendTo2L(id, newMsg("clip", "", map[string]string{"text": text}))
		}
	}
}

func (c *Core) onClip(k *conn, m Msg) {
	var d struct{ Text string }
	if json.Unmarshal(m.D, &d) != nil || d.Text == "" || len(d.Text) > maxClip {
		return
	}
	c.mu.Lock()
	ok := c.allowedL(k.id, PermClipboard) && d.Text != c.lastClip
	if ok {
		c.lastClip = d.Text
	}
	c.mu.Unlock()
	if ok {
		c.emit(map[string]any{"type": "clip", "device": k.id, "name": k.hello.Name, "text": d.Text})
	}
}

// ---- bildirimler ----

type Notif struct {
	Key   string `json:"key"`
	Pkg   string `json:"pkg"`
	App   string `json:"app"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

func (c *Core) notifPost(n Notif) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, ok := c.d.Settings.NotifApps[n.Pkg]
	if !ok {
		if len(c.d.Settings.NotifApps) > 1000 {
			return
		}
		a = NotifApp{Name: n.App, On: true}
		c.d.Settings.NotifApps[n.Pkg] = a
		c.save()
		c.touch()
	}
	if !a.On {
		return
	}
	for id := range c.conns {
		if c.allowedL(id, PermNotif) {
			c.sendTo2L(id, newMsg("notif", "", n))
		}
	}
}

func (c *Core) notifGone(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id := range c.conns {
		if c.allowedL(id, PermNotif) {
			c.sendTo2L(id, newMsg("notif.gone", "", map[string]string{"key": key}))
		}
	}
}

// ---- uzaktan istekler ----

var methodPerm = map[string]string{
	"info.get": PermInfo, "media.get": PermMedia, "media.cmd": PermMedia, "volume.get": PermVolume, "volume.set": PermVolume,
	"commands.list": PermCommands, "commands.run": PermCommands, "power.lock": PermPower, "power.screenOff": PermPower, "power.suspend": PermPower,
	"screen.get": PermScreen, "presenter.key": PermPresenter,
}

type request struct {
	M string          `json:"m"`
	P json.RawMessage `json:"p,omitempty"`
}

type response struct {
	R json.RawMessage `json:"r,omitempty"`
	E string          `json:"e,omitempty"`
}

type hostReq struct {
	dev, id string
	at      time.Time
}

func (c *Core) remote(dev, method string, params json.RawMessage, wait time.Duration) (json.RawMessage, error) {
	id := randID()
	w := make(chan Msg, 1)
	c.mu.Lock()
	k := c.conns[dev]
	if k == nil || c.d.Peers[dev] == nil {
		c.mu.Unlock()
		return nil, errOffline
	}
	c.calls[dev+id] = w
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.calls, dev+id); c.mu.Unlock() }()
	k.send(newMsg("req", id, request{method, params}))
	select {
	case m := <-w:
		var r response
		if json.Unmarshal(m.D, &r) != nil {
			return nil, errors.New("geçersiz yanıt")
		}
		if r.E != "" {
			return nil, errors.New(cleanLabel(r.E, 300))
		}
		return r.R, nil
	case <-k.done:
		return nil, errOffline
	case <-time.After(wait):
		return nil, errors.New("cihaz yanıt vermedi")
	case <-c.ctx.Done():
		return nil, errOffline
	}
}

func (c *Core) onRequest(k *conn, m Msg) {
	var q request
	if json.Unmarshal(m.D, &q) != nil || len(m.I) > 64 {
		return
	}
	reply := func(r any, e string) {
		x := response{E: e}
		if e == "" {
			x.R, _ = json.Marshal(r)
		}
		k.send(newMsg("res", m.I, x))
	}
	perm, known := methodPerm[q.M]
	c.mu.Lock()
	defer c.mu.Unlock()
	if !known {
		reply(nil, "Bu cihaz bu işlemi desteklemiyor")
		return
	}
	if !c.allowedL(k.id, perm) {
		reply(nil, "Bu işlem için izin verilmemiş")
		return
	}
	host := func(method string, p any) {
		if len(c.hostReqs) > 64 {
			for id, h := range c.hostReqs {
				if time.Since(h.at) > time.Minute {
					delete(c.hostReqs, id)
				}
			}
		}
		id := randID()
		c.hostReqs[id] = hostReq{k.id, m.I, time.Now()}
		c.emit(map[string]any{"type": "host", "req": id, "device": k.id, "name": k.hello.Name, "method": method, "params": p})
	}
	switch q.M {
	case "commands.list":
		l := []Command{}
		for _, x := range c.d.Settings.Commands {
			l = append(l, Command{ID: x.ID, Name: x.Name, Confirm: x.Confirm}) // komutun kendisi gösterilmez
		}
		reply(l, "")
	case "commands.run":
		var p struct{ ID string }
		json.Unmarshal(q.P, &p)
		for _, x := range c.d.Settings.Commands {
			if x.ID != p.ID || x.ID == "" {
				continue
			}
			c.logL(k.id, "command", x.Name)
			if !x.Confirm {
				host("command.exec", map[string]string{"cmd": x.Cmd, "name": x.Name})
				return
			}
			for _, o := range c.prompts {
				if o.Kind == "command" {
					reply(nil, "Bilgisayarda onay bekleyen başka bir komut var")
					return
				}
			}
			pr := &Prompt{Kind: "command", Device: k.id, Name: k.hello.Name, OS: k.hello.OS, Text: x.Name}
			done := false
			fin := func(ok bool, why string) {
				c.mu.Lock()
				defer c.mu.Unlock()
				if done {
					return
				}
				done = true
				c.dropPromptL(pr)
				if ok {
					host("command.exec", map[string]string{"cmd": x.Cmd, "name": x.Name})
				} else {
					reply(nil, why)
				}
			}
			pr.answer = func(a Answer) { fin(a.OK, "Bilgisayarda reddedildi") }
			c.addPromptL(pr)
			time.AfterFunc(40*time.Second, func() { fin(false, "Bilgisayarda onaylanmadı") })
			return
		}
		reply(nil, "Komut bulunamadı")
	default:
		if strings.HasPrefix(q.M, "power.") {
			c.logL(k.id, "power", q.M)
		}
		p := map[string]any{}
		json.Unmarshal(q.P, &p)
		host(q.M, p)
	}
}

func (c *Core) hostReply(req string, result json.RawMessage, e string) error {
	c.mu.Lock()
	h, ok := c.hostReqs[req]
	delete(c.hostReqs, req)
	c.mu.Unlock()
	if !ok {
		return errors.New("istek süresi dolmuş")
	}
	c.sendTo(h.dev, newMsg("res", h.id, response{result, e}))
	return nil
}

// pollInfo bağlı cihazın pil ve depolama bilgisini dakikada bir, arayüz ekranda değilken beş dakikada bir yeniler.
func (c *Core) pollInfo(k *conn) {
	for {
		poke := c.poked()
		if r, err := c.remote(k.id, "info.get", nil, 10*time.Second); err == nil && len(r) < 8<<10 {
			c.mu.Lock()
			k.info = r
			c.mu.Unlock()
			c.touch()
		}
		wait := time.Minute
		if c.isQuiet() {
			wait = 5 * time.Minute
		}
		select {
		case <-k.done:
			return
		case <-c.ctx.Done():
			return
		case <-poke:
		case <-time.After(wait):
		}
	}
}

func (c *Core) ping(dev string) (float64, error) {
	c.mu.Lock()
	k := c.conns[dev]
	if k != nil {
		k.pingAt, k.rtt = time.Now(), 0
	}
	c.mu.Unlock()
	if k == nil || !k.send(Msg{T: "ping"}) {
		return 0, errOffline
	}
	for i := 0; i < 250; i++ {
		time.Sleep(20 * time.Millisecond)
		c.mu.Lock()
		r := k.rtt
		c.mu.Unlock()
		if r > 0 {
			return r, nil
		}
	}
	return 0, errors.New("yanıt gelmedi")
}

// ---- hız testi ----

const speedTime = 3 * time.Second

func pump(n net.Conn) error {
	buf := make([]byte, 4+chunkSize)
	rand.Read(buf[4:])
	for end := time.Now().Add(speedTime); time.Now().Before(end); {
		n.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := writeChunk(n, buf, chunkSize); err != nil {
			return err
		}
	}
	return writeChunk(n, buf, 0)
}

func drain(n net.Conn) (float64, error) {
	buf := make([]byte, chunkSize)
	var total int64
	var t0 time.Time
	for {
		n.SetReadDeadline(time.Now().Add(10 * time.Second))
		m, err := readChunk(n, buf)
		if err != nil {
			return 0, err
		}
		if t0.IsZero() {
			t0 = time.Now()
			continue
		}
		if m == 0 {
			return float64(total) / max(time.Since(t0).Seconds(), 0.001), nil
		}
		total += int64(m)
	}
}

type speedRes struct {
	Up   float64 `json:"up"` // bayt/sn
	Down float64 `json:"down"`
	RTT  float64 `json:"rtt"`
}

func (c *Core) speed(dev string) (speedRes, error) {
	var r speedRes
	r.RTT, _ = c.ping(dev)
	n, err := c.dataConn(dev, "speed", randID())
	if err != nil {
		return r, err
	}
	defer n.Close()
	if err = pump(n); err != nil {
		return r, err
	}
	n.SetReadDeadline(time.Now().Add(20 * time.Second))
	if err = readFrame(n, 4096, &r.Up); err != nil {
		return r, err
	}
	r.Down, err = drain(n)
	return r, err
}

func (c *Core) serveSpeed(n net.Conn) {
	v, err := drain(n)
	if err != nil || writeFrame(n, v) != nil || pump(n) != nil {
		return
	}
	n.SetReadDeadline(time.Now().Add(15 * time.Second))
	io.ReadFull(n, make([]byte, 1)) // karşı taraf okumayı bitirip kapatsın
}

// ---- kamera akışı ----
// Kareler tek tek JPEG gider. Ağ yavaşsa kareler birikmez, yalnızca en yenisi gönderilir ve gösterilir.

type stream struct {
	id, dev string
	in      bool
	n       net.Conn
	mu      sync.Mutex
	frame   []byte
	fresh   bool
	wake    chan struct{}
	done    chan struct{}
	once    sync.Once
}

const maxFrame = 4 << 20

func (s *stream) close() { s.once.Do(func() { close(s.done); s.n.Close() }) }

func (s *stream) put(b []byte) bool {
	s.mu.Lock()
	was := s.fresh
	s.frame, s.fresh = b, true
	s.mu.Unlock()
	return !was
}

func (s *stream) take() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.fresh {
		return nil
	}
	s.fresh = false
	return s.frame
}

func (c *Core) streamOpen(dev string) (string, error) {
	c.mu.Lock()
	k := c.conns[dev]
	ok := k != nil && k.granted[PermCamera]
	c.mu.Unlock()
	if k == nil {
		return "", errOffline
	}
	if !ok {
		return "", errors.New("Karşı cihaz kamera görüntüsüne izin vermiyor")
	}
	s := &stream{id: randID(), dev: dev, wake: make(chan struct{}, 1), done: make(chan struct{})}
	n, err := c.dataConn(dev, "cam", s.id)
	if err != nil {
		return "", err
	}
	s.n = n
	c.mu.Lock()
	c.streams[s.id] = s
	c.mu.Unlock()
	c.bg(func() { // karşı taraf pencereyi kapatınca bağlantı da kapanır
		n.Read(make([]byte, 1))
		s.close()
	})
	c.bg(func() {
		defer c.streamEnd(s)
		for {
			select {
			case <-s.done:
				return
			case <-c.ctx.Done():
				return
			case <-s.wake:
			}
			b := s.take()
			if b == nil {
				continue
			}
			n.SetWriteDeadline(time.Now().Add(10 * time.Second))
			buf := make([]byte, 4+len(b))
			copy(buf[4:], b)
			if writeChunk(n, buf, len(b)) != nil {
				return
			}
		}
	})
	return s.id, nil
}

// SendFrame kameradan gelen kareyi akışa bırakır.
func (c *Core) SendFrame(id string, jpeg []byte) bool {
	c.mu.Lock()
	s := c.streams[id]
	c.mu.Unlock()
	if s == nil || s.in || len(jpeg) == 0 || len(jpeg) > maxFrame {
		return false
	}
	s.put(append([]byte(nil), jpeg...))
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return true
}

// TakeFrame gelen akışın en yeni karesini verir, yenisi yoksa nil döner.
func (c *Core) TakeFrame(id string) []byte {
	c.mu.Lock()
	s := c.streams[id]
	c.mu.Unlock()
	if s == nil || !s.in {
		return nil
	}
	return s.take()
}

func (c *Core) streamClose(id string) {
	c.mu.Lock()
	s := c.streams[id]
	c.mu.Unlock()
	if s != nil {
		s.close()
	}
}

func (c *Core) streamEnd(s *stream) {
	s.close()
	c.mu.Lock()
	delete(c.streams, s.id)
	c.mu.Unlock()
	c.emit(map[string]any{"type": "camera.end", "stream": s.id, "device": s.dev})
}

func (c *Core) serveStream(dev, id string, n net.Conn) {
	s := &stream{id: id, dev: dev, in: true, n: n, done: make(chan struct{})}
	c.mu.Lock()
	ok := c.allowedL(dev, PermCamera) && hasCap(c.cfg.Caps, "camera.view")
	k := c.conns[dev]
	for _, o := range c.streams {
		ok = ok && !o.in // tek pencere
	}
	if ok && k != nil {
		c.streams[id] = s
	}
	c.mu.Unlock()
	if !ok || k == nil {
		return
	}
	c.emit(map[string]any{"type": "camera.start", "stream": id, "device": dev, "name": k.hello.Name})
	defer c.streamEnd(s)
	for {
		n.SetReadDeadline(time.Now().Add(20 * time.Second))
		buf := make([]byte, 0, 256<<10)
		buf = buf[:cap(buf)]
		m, err := readChunkGrow(n, &buf, maxFrame)
		if err != nil || m == 0 {
			return
		}
		if s.put(buf[:m]) {
			c.emit(map[string]any{"type": "camera.frame", "stream": id})
		}
	}
}

func hasCap(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
