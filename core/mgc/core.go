// Package mgc, MG Connect'in üç platformda da çalışan ortak çekirdeğidir.
// Yalnızca Go standart kütüphanesini kullanır.
package mgc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	Version     = "0.1.4"
	DefaultPort = 47810
)

type Config struct {
	DataDir     string   `json:"dataDir"`
	PartsDir    string   `json:"partsDir"` // boşsa hedef klasörün içinde
	Name        string   `json:"name"`
	OS          string   `json:"os"` // linux, android, ios
	Model       string   `json:"model"`
	DownloadDir string   `json:"downloadDir"`
	SyncDir     string   `json:"syncDir"`
	Quiet       bool     `json:"quiet"` // arayüz ekranda olmadan başlatıldı
	Caps        []string `json:"caps"`
	Port        int      `json:"port"`
	NoUDP       bool     `json:"noUDP"`    // iOS yayın paketine izin vermez, orada Bonjour kullanılır
	Loopback    bool     `json:"loopback"` // yalnızca testler için
}

type NetAddr struct {
	IP    string `json:"ip"`
	Bcast string `json:"bcast"`
}

type found struct {
	id, name, os, host string
	port               int
	at                 time.Time
}

type Core struct {
	mu        sync.Mutex
	cfg       Config
	idn       *identity
	d         *disk
	ln        net.Listener
	udp       *net.UDPConn
	port      int
	conns     map[string]*conn
	seen      map[string]*found
	dialing   map[string]bool
	retry     map[string]*retryState
	prompts   []*Prompt
	transfers map[string]*Transfer
	order     []string
	past      map[string]string // biten gelen aktarımlar: hata ya da boş
	waiters   map[string]chan net.Conn
	calls     map[string]chan Msg
	hostReqs  map[string]hostReq
	netAddrs  []NetAddr
	netSet    bool
	qr        *qrOffer
	unpairedN int
	pairBlock map[string]time.Time
	lastClip  string
	streams   map[string]*stream
	syncs     map[string]*syncState
	hashes    map[string]hashEntry
	saveCh    chan struct{}
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	inbound   chan struct{}
	evMu      sync.Mutex
	events    []any
	dirty     bool
	evWake    chan struct{}
	lastState time.Time
	quiet     bool          // arayüz ekranda değil
	poke      chan struct{} // kapanınca bekleyen döngüler uyanır
	lostAt    time.Time     // son kopma
	prog      chan struct{}
}

type retryState struct {
	next  time.Time
	delay time.Duration
}

func randID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func Start(cfg Config) (*Core, error) {
	if cfg.DataDir == "" || cfg.DownloadDir == "" {
		return nil, errors.New("dataDir ve downloadDir gerekli")
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	idn, err := loadIdentity(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	d, err := loadDisk(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	s := &d.Settings
	if s.Name == "" {
		s.Name = cleanLabel(cfg.Name, 40)
	}
	if s.Name == "" {
		s.Name = "MG Connect"
	}
	// iOS'ta uygulama klasörünün yolu güncellemede değişir, bu yüzden orada kayıtlı yol kullanılmaz.
	if s.DownloadDir == "" || cfg.OS != "linux" {
		s.DownloadDir = cfg.DownloadDir
	}
	if s.SyncDir == "" || cfg.OS != "linux" {
		if cfg.OS == "android" && s.SyncDir != "" && s.SyncDir != cfg.SyncDir {
			forgetSync(cfg.DataDir) // klasör başka yere taşındı, eksik dosyalar silinmiş sayılmasın
		}
		s.SyncDir = cfg.SyncDir
	}
	c := &Core{quiet: cfg.Quiet, cfg: cfg, idn: idn, d: d, conns: map[string]*conn{}, seen: map[string]*found{}, dialing: map[string]bool{}, retry: map[string]*retryState{},
		transfers: map[string]*Transfer{}, past: map[string]string{}, waiters: map[string]chan net.Conn{}, calls: map[string]chan Msg{}, hostReqs: map[string]hostReq{},
		pairBlock: map[string]time.Time{}, streams: map[string]*stream{}, syncs: map[string]*syncState{}, hashes: map[string]hashEntry{},
		saveCh: make(chan struct{}, 1), inbound: make(chan struct{}, 32), evWake: make(chan struct{}, 1), poke: make(chan struct{}), prog: make(chan struct{}, 1)}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	if err := c.listen(); err != nil {
		return nil, err
	}
	if !cfg.NoUDP {
		c.listenUDP()
	}
	c.bg(c.acceptLoop)
	c.bg(c.maintain)
	c.bg(c.saver)
	c.bg(c.progressLoop)
	c.touch()
	return c, nil
}

func (c *Core) bg(f func()) {
	c.wg.Add(1)
	go func() { defer c.wg.Done(); f() }()
}

func (c *Core) Stop() {
	c.cancel()
	c.mu.Lock()
	c.ln.Close()
	if c.udp != nil {
		c.udp.Close()
	}
	for _, k := range c.conns {
		k.close()
	}
	for _, t := range c.transfers {
		t.dropConn()
	}
	c.mu.Unlock()
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	c.saveNow()
}

func (c *Core) ID() string { return c.idn.id }
func (c *Core) Port() int  { return c.port }

func (c *Core) listen() error {
	host := ""
	if c.cfg.Loopback {
		host = "127.0.0.1"
	}
	p := c.cfg.Port
	if p == 0 {
		p = DefaultPort
	}
	var err error
	if p > 0 {
		for i := 0; i < 10; i++ {
			if c.ln, err = net.Listen("tcp", net.JoinHostPort(host, itoa(p+i))); err == nil {
				break
			}
		}
	}
	if c.ln == nil {
		if c.ln, err = net.Listen("tcp", net.JoinHostPort(host, "0")); err != nil {
			return err
		}
	}
	c.port = c.ln.Addr().(*net.TCPAddr).Port
	return nil
}

// ---- kalıcı kayıt ----

func (c *Core) save() {
	select {
	case c.saveCh <- struct{}{}:
	default:
	}
}

func (c *Core) saver() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.saveCh:
			c.saveNow()
			select {
			case <-c.ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
}

func (c *Core) saveNow() {
	c.mu.Lock()
	b, err := json.MarshalIndent(c.d, "", " ")
	if err == nil {
		err = writeAtomic(filepath.Join(c.cfg.DataDir, "state.json"), b)
	}
	c.mu.Unlock()
	if err != nil {
		c.emit(map[string]any{"type": "error", "text": "Ayarlar kaydedilemedi: " + err.Error()})
	}
}

func (c *Core) logL(dev, kind, text string) {
	n := dev
	if p := c.d.Peers[dev]; p != nil {
		n = p.Name
	} else if f := c.seen[dev]; f != nil {
		n = f.name
	}
	c.d.Log = append(c.d.Log, LogEntry{time.Now().Unix(), dev, n, kind, text})
	if len(c.d.Log) > 200 {
		c.d.Log = append([]LogEntry(nil), c.d.Log[len(c.d.Log)-200:]...)
	}
	c.save()
}

// ---- olaylar ----

// touch arayüzün görüntüsünü yeniler. Ardışık değişiklikler tek olayda birleşir.
func (c *Core) touch() {
	c.evMu.Lock()
	c.dirty = true
	c.evMu.Unlock()
	c.wake()
	select {
	case c.prog <- struct{}{}:
	default:
	}
}

func (c *Core) wake() {
	select {
	case c.evWake <- struct{}{}:
	default:
	}
}

func (c *Core) emit(ev any) {
	c.evMu.Lock()
	if len(c.events) < 2000 {
		c.events = append(c.events, ev)
	}
	c.evMu.Unlock()
	c.wake()
}

// NextEvent sıradaki olayı JSON olarak verir, süre dolarsa boş döner. Tek bir okuyucu çağırmalıdır.
func (c *Core) NextEvent(wait time.Duration) string {
	end := time.Now().Add(wait)
	for {
		c.evMu.Lock()
		if len(c.events) > 0 {
			e := c.events[0]
			c.events = c.events[1:]
			c.evMu.Unlock()
			b, _ := json.Marshal(e)
			return string(b)
		}
		left := time.Until(end)
		if c.dirty {
			if g := time.Until(c.lastState.Add(80 * time.Millisecond)); g <= 0 {
				c.dirty = false
				c.lastState = time.Now()
				c.evMu.Unlock()
				b, _ := json.Marshal(map[string]any{"type": "state", "state": c.State()})
				return string(b)
			} else if g < left {
				left = g
			}
		}
		c.evMu.Unlock()
		if time.Until(end) <= 0 || c.ctx.Err() != nil {
			return ""
		}
		select {
		case <-c.evWake:
		case <-c.ctx.Done():
		case <-time.After(left):
		}
	}
}

// ---- arayüzün gördüğü durum ----

type DeviceView struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	OS        string          `json:"os"`
	Model     string          `json:"model"`
	Paired    bool            `json:"paired"`
	Connected bool            `json:"connected"`
	Online    bool            `json:"online"`
	Addr      string          `json:"addr"`
	RTT       float64         `json:"rtt"`
	Caps      []string        `json:"caps"`
	Perms     map[string]bool `json:"perms"`
	Granted   map[string]bool `json:"granted"`
	Rules     Rules           `json:"rules"`
	LastSeen  int64           `json:"lastSeen"`
	PairedAt  int64           `json:"pairedAt"`
	Info      json.RawMessage `json:"info,omitempty"`
	Sync      *SyncView       `json:"sync,omitempty"`
}

type StateView struct {
	Self struct {
		ID    string   `json:"id"`
		Name  string   `json:"name"`
		OS    string   `json:"os"`
		Port  int      `json:"port"`
		Addrs []string `json:"addrs"`
		Ver   string   `json:"version"`
	} `json:"self"`
	Settings  Settings       `json:"settings"`
	Devices   []DeviceView   `json:"devices"`
	Transfers []TransferView `json:"transfers"`
	History   []HistoryItem  `json:"history"`
	Prompts   []Prompt       `json:"prompts"`
	Log       []LogEntry     `json:"log"`
	QR        bool           `json:"qr"`
}

func (c *Core) State() StateView {
	addrs := c.localAddrs()
	c.mu.Lock()
	defer c.mu.Unlock()
	var s StateView
	s.Self.ID, s.Self.Name, s.Self.OS, s.Self.Port, s.Self.Addrs, s.Self.Ver = c.idn.id, c.d.Settings.Name, c.cfg.OS, c.port, addrs, Version
	s.Settings = c.d.Settings
	s.Settings.Commands = append([]Command{}, c.d.Settings.Commands...)
	s.Settings.NotifApps = map[string]NotifApp{}
	for k, v := range c.d.Settings.NotifApps {
		s.Settings.NotifApps[k] = v
	}
	s.QR = c.qr != nil
	s.Devices, s.Transfers, s.Prompts = []DeviceView{}, []TransferView{}, []Prompt{}
	ids := map[string]bool{}
	for id := range c.d.Peers {
		ids[id] = true
	}
	for id := range c.seen {
		ids[id] = true
	}
	for id := range c.conns {
		ids[id] = true
	}
	for id := range ids {
		v := DeviceView{ID: id, Caps: []string{}, Perms: map[string]bool{}, Granted: map[string]bool{}, Rules: Rules{Exts: []string{}}}
		if f := c.seen[id]; f != nil {
			v.Name, v.OS, v.Online, v.Addr = f.name, f.os, true, net.JoinHostPort(f.host, itoa(f.port))
		}
		if p := c.d.Peers[id]; p != nil {
			v.Name, v.OS, v.Model, v.Paired, v.LastSeen, v.PairedAt = p.Name, p.OS, p.Model, true, p.LastSeen, p.PairedAt
			v.Caps = append(v.Caps, p.Caps...)
			for k, b := range p.Perms {
				v.Perms[k] = b
			}
			v.Rules = Rules{p.Rules.Auto, p.Rules.MaxMB, append([]string{}, p.Rules.Exts...)}
			v.Sync = c.syncViewL(id)
		}
		if k := c.conns[id]; k != nil {
			v.Connected, v.Online, v.Addr, v.RTT, v.Info = true, true, k.addr(), k.rtt, k.info
			if !v.Paired {
				v.Name, v.OS, v.Model = k.hello.Name, k.hello.OS, k.hello.Model
			}
			for q, b := range k.granted {
				v.Granted[q] = b
			}
		}
		s.Devices = append(s.Devices, v)
	}
	rank := func(v DeviceView) int {
		switch {
		case v.Paired && v.Connected:
			return 0
		case v.Paired:
			return 1
		}
		return 2
	}
	sort.Slice(s.Devices, func(i, j int) bool {
		a, b := s.Devices[i], s.Devices[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	for _, id := range c.order {
		if t := c.transfers[id]; t != nil {
			s.Transfers = append(s.Transfers, t.viewL(c))
		}
	}
	for _, p := range c.prompts {
		s.Prompts = append(s.Prompts, *p)
	}
	s.History = append([]HistoryItem{}, c.d.History...)
	s.Log = append([]LogEntry{}, c.d.Log...)
	return s
}

func (c *Core) allowedL(dev, perm string) bool {
	p := c.d.Peers[dev]
	return p != nil && p.Perms[perm]
}

func (c *Core) allowed(dev, perm string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.allowedL(dev, perm)
}

// ---- kullanıcıya sorulanlar ----

type Prompt struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"` // pair, files, command
	Device    string   `json:"device"`
	Name      string   `json:"name"`
	OS        string   `json:"os"`
	Code      string   `json:"code,omitempty"`
	Waiting   bool     `json:"waiting,omitempty"` // biz onayladık, karşı taraf bekleniyor
	Text      string   `json:"text,omitempty"`
	Files     []string `json:"files,omitempty"`
	Count     int      `json:"count,omitempty"`
	Total     int64    `json:"total,omitempty"`
	Conflicts []string `json:"conflicts,omitempty"`
	Dir       string   `json:"dir,omitempty"`

	answer func(Answer)
}

type Answer struct {
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Policy string `json:"policy"` // rename, overwrite, skip
	Dir    string `json:"dir"`
}

func (c *Core) addPromptL(p *Prompt) {
	p.ID = randID()
	c.prompts = append(c.prompts, p)
	c.touch()
	c.emit(map[string]any{"type": "prompt", "prompt": *p})
}

func (c *Core) dropPromptL(p *Prompt) bool {
	for i, q := range c.prompts {
		if q == p {
			c.prompts = append(c.prompts[:i:i], c.prompts[i+1:]...)
			c.touch()
			c.emit(map[string]any{"type": "prompt.gone", "id": p.ID})
			return true
		}
	}
	return false
}

func (c *Core) answerPrompt(a Answer) error {
	c.mu.Lock()
	for _, p := range c.prompts {
		if p.ID == a.ID && !(p.Waiting && a.OK) {
			f := p.answer
			c.mu.Unlock()
			f(a)
			return nil
		}
	}
	c.mu.Unlock()
	return errors.New("bu soru artık geçerli değil")
}
