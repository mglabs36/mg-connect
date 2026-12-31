package mgc

import (
	"encoding/json"
	"net"
	"net/netip"
	"sort"
	"strings"
	"time"
)

// Keşif iki yoldan yürür: UDP yayını (Linux ve Android) ve platformun mDNS'i (üçü de).
// Platform bulduğu cihazı "peer.found" çağrısıyla bildirir. İkisi de kimlik kanıtı sayılmaz, kimliği TLS kanıtlar.
type beacon struct {
	MGC   int    `json:"mgc"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	OS    string `json:"os"`
	Port  int    `json:"port"`
	Reply bool   `json:"reply,omitempty"`
}

func (c *Core) listenUDP() {
	ip := net.IPv4zero
	if c.cfg.Loopback {
		ip = net.IPv4(127, 0, 0, 1)
	}
	for i := 0; i < 10; i++ {
		u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip, Port: DefaultPort + i})
		if err != nil {
			continue
		}
		c.udp = u
		enableBroadcast(u)
		c.bg(c.udpLoop)
		return
	}
}

func (c *Core) udpLoop() {
	buf := make([]byte, 2048)
	last := map[string]time.Time{}
	for {
		n, from, err := c.udp.ReadFromUDPAddrPort(buf)
		if err != nil {
			if c.ctx.Err() != nil {
				return
			}
			time.Sleep(200 * time.Millisecond)
			continue
		}
		var b beacon
		if json.Unmarshal(buf[:n], &b) != nil || b.MGC != 1 || b.ID == c.idn.id {
			continue
		}
		ip := from.Addr().Unmap()
		if !lanIP(ip) {
			continue
		}
		key := ip.String()
		if t, ok := last[key]; ok && time.Since(t) < 200*time.Millisecond {
			continue
		}
		if len(last) > 512 {
			last = map[string]time.Time{}
		}
		last[key] = time.Now()
		c.peerFound(b.ID, b.Name, b.OS, ip.String(), b.Port)
		if b.Reply {
			c.sendBeacon(net.UDPAddrFromAddrPort(from), false)
		}
	}
}

func (c *Core) sendBeacon(to *net.UDPAddr, reply bool) {
	c.mu.Lock()
	b, _ := json.Marshal(beacon{1, c.idn.id, c.d.Settings.Name, c.cfg.OS, c.port, reply})
	u := c.udp
	c.mu.Unlock()
	if u != nil {
		u.WriteToUDP(b, to)
	}
}

func (c *Core) announce() {
	if c.udp == nil || c.cfg.Loopback {
		return
	}
	set := map[string]bool{"255.255.255.255": true}
	for _, a := range c.interfaces() {
		if a.Bcast != "" {
			set[a.Bcast] = true
		}
	}
	for ip := range set {
		if p := net.ParseIP(ip); p != nil {
			c.sendBeacon(&net.UDPAddr{IP: p, Port: DefaultPort}, true)
		}
	}
}

// lanIP yalnızca yerel ağ adreslerini kabul eder
func lanIP(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLoopback() || cgnat.Contains(a)
}

var cgnat = netip.MustParsePrefix("100.64.0.0/10") // bazı erişim noktaları ve Tailscale

func (c *Core) interfaces() []NetAddr {
	c.mu.Lock()
	if c.netSet { // Android 11+ arayüz listesini uygulamaya vermez, Kotlin tarafı bildirir
		defer c.mu.Unlock()
		return append([]NetAddr(nil), c.netAddrs...)
	}
	c.mu.Unlock()
	var l []NetAddr
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagPointToPoint != 0 || virtualIf(i.Name) {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			ip, m := n.IP.To4(), net.IP(n.Mask).To4()
			if m == nil {
				continue
			}
			b := net.IPv4(ip[0]|^m[0], ip[1]|^m[1], ip[2]|^m[2], ip[3]|^m[3])
			l = append(l, NetAddr{ip.String(), b.String()})
		}
	}
	return l
}

func virtualIf(n string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "podman", "vmnet", "lxc", "utun", "awdl", "llw", "pdp_ip", "rmnet"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

func (c *Core) localAddrs() []string {
	l := []string{}
	for _, a := range c.interfaces() {
		if ip, err := netip.ParseAddr(a.IP); err == nil && !ip.IsLinkLocalUnicast() {
			l = append(l, a.IP)
		}
	}
	if c.cfg.Loopback {
		l = []string{"127.0.0.1"}
	}
	sort.Strings(l)
	return l
}

func (c *Core) peerFound(id, name, os, host string, port int) {
	if !validID(id) || id == c.idn.id || port < 1 || port > 65535 {
		return
	}
	name = cleanLabel(name, 40)
	if name == "" {
		name = "Adsız cihaz"
	}
	c.mu.Lock()
	f := c.seen[id]
	if f == nil && len(c.seen) >= 100 {
		c.mu.Unlock()
		return
	}
	changed := f == nil || f.name != name || f.host != host || f.port != port
	c.seen[id] = &found{id, name, cleanLabel(os, 12), host, port, time.Now()}
	p := c.d.Peers[id]
	need := p != nil && c.conns[id] == nil && !c.dialing[id]
	if need {
		if r := c.retry[id]; r != nil && !changed && time.Now().Before(r.next) {
			need = false
		}
	}
	c.mu.Unlock()
	if changed {
		c.touch()
	}
	if need {
		c.bg(func() { c.dial(net.JoinHostPort(host, itoa(port)), id) })
	}
}

func (c *Core) peerLost(id string) {
	c.mu.Lock()
	delete(c.seen, id)
	c.mu.Unlock()
	c.touch()
}

func (c *Core) netChanged() {
	c.mu.Lock()
	c.seen = map[string]*found{}
	c.retry = map[string]*retryState{}
	ks := make([]*conn, 0, len(c.conns))
	for _, k := range c.conns {
		ks = append(ks, k)
	}
	c.mu.Unlock()
	// Eski ağın bağlantıları ölmüş olabilir: kısa sürede yanıt gelmezse kapanırlar
	for _, k := range ks {
		k.tc.SetReadDeadline(time.Now().Add(4 * time.Second))
		k.send(Msg{T: "ping"})
	}
	c.touch()
	c.announce()
}

// maintain keşif duyurularını ve kopan cihazlara yeniden bağlanmayı yürütür.
func (c *Core) maintain() {
	c.announce()
	c.cleanParts()
	start := time.Now()
	lastAnn, lastScan := start, start
	for {
		c.mu.Lock()
		// Kopmadan hemen sonra arka planda da sık denenir, uzun süre bulunamayan cihaz için pil harcanmaz
		quiet, calm := c.quiet, c.quiet && time.Since(c.lostAt) > 2*time.Minute
		poke, wait := c.poke, 500*time.Millisecond
		if quiet && time.Since(c.lostAt) > 15*time.Second {
			wait = 5 * time.Second
		}
		c.mu.Unlock()
		select {
		case <-c.ctx.Done():
			return
		case <-poke:
		case <-time.After(wait):
		}
		c.mu.Lock()
		every, slowest, scan := 60*time.Second, time.Minute, 20*time.Second
		for id := range c.d.Peers {
			if c.conns[id] == nil {
				every = 10 * time.Second
			}
		}
		if len(c.d.Peers) == 0 || time.Since(start) < 30*time.Second {
			every = 5 * time.Second
		}
		if quiet {
			scan = time.Minute
		}
		if calm {
			every, slowest = max(every*6, time.Minute), 5*time.Minute
		}
		for id, f := range c.seen {
			if c.udp != nil && time.Since(f.at) > 3*time.Minute && c.conns[id] == nil {
				delete(c.seen, id)
				c.touch()
			}
		}
		type job struct {
			id string
			a  []string
		}
		var jobs []job
		now := time.Now()
		for id, p := range c.d.Peers {
			if c.conns[id] != nil || c.dialing[id] {
				continue
			}
			r := c.retry[id]
			if r == nil {
				r = &retryState{delay: time.Second}
				c.retry[id] = r
			}
			if now.Before(r.next) {
				continue
			}
			r.delay = min(r.delay*2, slowest)
			r.next = now.Add(r.delay)
			a := append([]string(nil), p.Addrs...)
			if f := c.seen[id]; f != nil {
				s := net.JoinHostPort(f.host, itoa(f.port))
				a = append([]string{s}, a...)
			}
			jobs = append(jobs, job{id, a})
		}
		if c.qr != nil && now.After(c.qr.until) {
			c.qr = nil
			c.touch()
		}
		c.mu.Unlock()
		for _, j := range jobs {
			c.bg(func() {
				tried := map[string]bool{}
				for _, a := range j.a {
					if tried[a] {
						continue
					}
					tried[a] = true
					if _, err := c.dial(a, j.id); err == nil {
						return
					}
				}
			})
		}
		if time.Since(lastAnn) > every {
			lastAnn = time.Now()
			c.announce()
		}
		if time.Since(lastScan) > scan {
			lastScan = time.Now()
			c.syncScan()
		}
	}
}

// addManual elle girilen adresi arar.
func (c *Core) addManual(host string, port int) (string, error) {
	if port == 0 {
		port = DefaultPort
	}
	id, err := c.dial(net.JoinHostPort(strings.TrimSpace(host), itoa(port)), "")
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	if k := c.conns[id]; k != nil {
		c.seen[id] = &found{id, k.hello.Name, k.hello.OS, k.host(), k.hello.Port, time.Now()}
	}
	c.mu.Unlock()
	c.touch()
	return id, nil
}
