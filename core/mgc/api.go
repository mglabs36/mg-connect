package mgc

import (
	"encoding/json"
	"errors"
	"net/netip"
	"path/filepath"
	"strings"
	"time"
)

// Call arayüzlerin tek giriş kapısıdır: {"m":"ad", ...alanlar} alır, {"ok":true,"r":...} ya da {"ok":false,"e":"..."} verir.
// Ağ bekleyen çağrılar bloklar, bu yüzden ana iş parçacığından çağrılmamalıdır.
func (c *Core) Call(req string) string {
	r, err := c.call([]byte(req))
	out := map[string]any{"ok": err == nil}
	if err != nil {
		out["e"] = err.Error()
	} else if r != nil {
		out["r"] = r
	}
	b, _ := json.Marshal(out)
	return string(b)
}

type args struct {
	M      string          `json:"m"`
	Device string          `json:"device"`
	ID     string          `json:"id"`
	Host   string          `json:"host"`
	Port   int             `json:"port"`
	Name   string          `json:"name"`
	OS     string          `json:"os"`
	URL    string          `json:"url"`
	Text   string          `json:"text"`
	Items  []SendItem      `json:"items"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
	Perms  map[string]bool `json:"perms"`
	Rules  *Rules          `json:"rules"`
	Answer Answer          `json:"answer"`
	Notif  Notif           `json:"notif"`
	Addrs  []NetAddr       `json:"addrs"`
	Set    json.RawMessage `json:"set"`
	On     bool            `json:"on"`
}

func (c *Core) call(raw []byte) (any, error) {
	var a args
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, errors.New("geçersiz çağrı")
	}
	switch a.M {
	case "state":
		return c.State(), nil
	case "peer.found":
		h := strings.TrimPrefix(a.Host, "::ffff:")
		ip, err := netip.ParseAddr(h)
		if err != nil || !lanIP(ip) && !c.sameSubnet(ip) {
			return nil, errors.New("yerel olmayan adres")
		}
		c.peerFound(a.ID, a.Name, a.OS, h, a.Port)
	case "peer.lost":
		c.peerLost(a.ID)
	case "peer.add":
		return c.addManual(a.Host, a.Port)
	case "net.changed":
		c.mu.Lock()
		if a.Addrs != nil {
			c.netAddrs, c.netSet = a.Addrs, true
		}
		c.mu.Unlock()
		c.netChanged()
	case "wake": // uygulama uykudan uyandı: dinleyici ve bağlantılar ölmüş olabilir
		c.relisten()
		c.netChanged()
	case "ui": // arayüz ekrana geldi ya da ekrandan gitti
		c.setQuiet(!a.On)
	case "refresh":
		c.mu.Lock()
		c.retry = map[string]*retryState{}
		c.mu.Unlock()
		c.announce()
	case "pair.start":
		return nil, c.pairStart(a.Device)
	case "pair.qr.show":
		return c.qrShow()
	case "pair.qr.hide":
		c.mu.Lock()
		c.qr = nil
		c.mu.Unlock()
		c.touch()
	case "pair.qr.scan":
		return nil, c.qrScan(a.URL)
	case "prompt.answer":
		return nil, c.answerPrompt(a.Answer)
	case "device.unpair":
		c.unpair(a.Device)
	case "device.perms":
		return nil, c.setPerm(a.Device, a.Perms)
	case "device.rules":
		return nil, c.setRules(a.Device, a.Rules)
	case "send":
		return c.sendFiles(a.Device, a.Items)
	case "transfer.pause", "transfer.resume", "transfer.cancel":
		return nil, c.control(a.ID, strings.TrimPrefix(a.M, "transfer."))
	case "history.clear":
		c.mu.Lock()
		c.d.History = nil
		c.mu.Unlock()
		c.save()
		c.touch()
	case "log.clear":
		c.mu.Lock()
		c.d.Log = nil
		c.mu.Unlock()
		c.save()
		c.touch()
	case "text":
		if a.Text == "" || len(a.Text) > maxText {
			return nil, errors.New("Metin boş ya da çok uzun")
		}
		c.mu.Lock()
		k := c.conns[a.Device]
		no := k != nil && !k.granted[PermText]
		c.mu.Unlock()
		if no {
			return nil, errors.New("Karşı cihaz sizden metin kabul etmiyor")
		}
		if !c.sendTo(a.Device, newMsg("text", "", map[string]string{"text": a.Text})) {
			return nil, errOffline
		}
	case "clip.local":
		c.clipLocal(a.Text)
	case "clip.send":
		if a.Text == "" || len(a.Text) > maxClip {
			return nil, errors.New("Pano boş ya da çok uzun")
		}
		c.mu.Lock()
		c.lastClip = a.Text
		k := c.conns[a.Device]
		no := k != nil && !k.granted[PermClipboard]
		c.mu.Unlock()
		if no {
			return nil, errors.New("Karşı cihazda pano paylaşımı kapalı")
		}
		if !c.sendTo(a.Device, newMsg("clip", "", map[string]string{"text": a.Text})) {
			return nil, errOffline
		}
	case "notif":
		c.notifPost(a.Notif)
	case "notif.gone":
		c.notifGone(a.ID)
	case "remote":
		wait := 15 * time.Second
		if a.Method == "commands.run" {
			wait = 60 * time.Second
		}
		r, err := c.remote(a.Device, a.Method, a.Params, wait)
		if err != nil {
			return nil, err
		}
		return r, nil
	case "host.reply":
		return nil, c.hostReply(a.ID, a.Result, a.Error)
	case "ping":
		return c.ping(a.Device)
	case "speed":
		return c.speed(a.Device)
	case "sync.now":
		return nil, c.syncNow(a.Device, true, true)
	case "stream.open":
		return c.streamOpen(a.Device)
	case "stream.close":
		c.streamClose(a.ID)
	case "qr":
		m, err := qrEncode([]byte(a.Text))
		if err != nil {
			return nil, err
		}
		return qrRows(m), nil
	case "settings":
		return nil, c.setSettings(a.Set)
	default:
		return nil, errors.New("bilinmeyen çağrı: " + a.M)
	}
	return nil, nil
}

// sameSubnet ağın verdiği genel IPv6 adreslerini de yerel sayar.
func (c *Core) sameSubnet(ip netip.Addr) bool { return ip.Is6() && ip.IsGlobalUnicast() }

func (c *Core) setRules(dev string, r *Rules) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.d.Peers[dev]
	if p == nil || r == nil {
		return errors.New("cihaz eşleşmemiş")
	}
	l := []string{}
	for _, e := range r.Exts {
		if e = strings.ToLower(strings.Trim(strings.TrimSpace(e), ".")); e != "" && len(l) < 50 {
			l = append(l, e)
		}
	}
	p.Rules = Rules{r.Auto, max(r.MaxMB, 0), l}
	c.save()
	c.touch()
	return nil
}

func (c *Core) setSettings(raw json.RawMessage) error {
	var n struct {
		Name        *string             `json:"name"`
		DownloadDir *string             `json:"downloadDir"`
		SyncDir     *string             `json:"syncDir"`
		Commands    []Command           `json:"commands"`
		NotifApps   map[string]NotifApp `json:"notifApps"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return errors.New("geçersiz ayar")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s, moved := &c.d.Settings, false
	if n.Name != nil {
		if v := cleanLabel(*n.Name, 40); v != "" {
			s.Name = v
		}
	}
	for _, x := range []struct {
		v *string
		d *string
	}{{n.DownloadDir, &s.DownloadDir}, {n.SyncDir, &s.SyncDir}} {
		if x.v != nil {
			if !filepath.IsAbs(*x.v) {
				return errors.New("Klasör yolu geçersiz")
			}
			v := filepath.Clean(*x.v)
			if x.d == &s.SyncDir && v != *x.d {
				moved = true
			}
			*x.d = v
		}
	}
	if n.Commands != nil {
		l := []Command{}
		for _, k := range n.Commands {
			k.Name = cleanLabel(k.Name, 60)
			if k.Name == "" || strings.TrimSpace(k.Cmd) == "" || len(l) >= 100 {
				continue
			}
			if k.ID == "" {
				k.ID = randID()
			}
			l = append(l, k)
		}
		s.Commands = l
	}
	for k, v := range n.NotifApps {
		s.NotifApps[k] = v
	}
	if moved {
		c.syncMovedL()
	}
	c.save()
	c.touch()
	return nil
}
