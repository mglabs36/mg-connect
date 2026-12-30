package mgc

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// İzin adları. İzin, karşı cihazın bu cihazda neye erişebileceğini belirler.
// Pano ve bildirimde aynı anahtar gönderme yönünü de açıp kapatır.
const (
	PermFiles     = "files"
	PermText      = "text"
	PermInfo      = "info"
	PermClipboard = "clipboard"
	PermNotif     = "notifications"
	PermMedia     = "media"
	PermVolume    = "volume"
	PermPresenter = "presenter"
	PermCommands  = "commands"
	PermPower     = "power"
	PermScreen    = "screen"
	PermCamera    = "camera"
	PermSync      = "sync"
)

var allPerms = []string{PermFiles, PermText, PermInfo, PermClipboard, PermNotif, PermMedia, PermVolume, PermPresenter, PermCommands, PermPower, PermScreen, PermCamera, PermSync}

// Yeni eşleşen cihaz yalnızca zararsız izinlerle başlar. Dosyalar yine de her seferinde sorulur.
func defaultPerms() map[string]bool {
	m := map[string]bool{}
	for _, p := range allPerms {
		m[p] = p == PermFiles || p == PermText || p == PermInfo || p == PermMedia || p == PermVolume || p == PermCamera
	}
	return m
}

type Rules struct {
	Auto  bool     `json:"auto"`
	MaxMB int64    `json:"maxMB"` // 0: sınırsız
	Exts  []string `json:"exts"`  // boş: hepsi
}

type Peer struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	OS       string          `json:"os"`
	Model    string          `json:"model"`
	Caps     []string        `json:"caps"`
	Perms    map[string]bool `json:"perms"`
	Rules    Rules           `json:"rules"`
	Addrs    []string        `json:"addrs"`
	PairedAt int64           `json:"pairedAt"`
	LastSeen int64           `json:"lastSeen"`
}

type Command struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Cmd     string `json:"cmd,omitempty"`
	Confirm bool   `json:"confirm"`
}

type NotifApp struct {
	Name string `json:"name"`
	On   bool   `json:"on"`
}

type Settings struct {
	Name        string              `json:"name"`
	DownloadDir string              `json:"downloadDir"`
	SyncDir     string              `json:"syncDir"`
	Commands    []Command           `json:"commands"`
	NotifApps   map[string]NotifApp `json:"notifApps"`
}

type LogEntry struct {
	Time   int64  `json:"time"`
	Device string `json:"device"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Text   string `json:"text,omitempty"`
}

type HistoryItem struct {
	ID       string `json:"id"`
	Device   string `json:"device"`
	Name     string `json:"name"`
	Peer     string `json:"peer"`
	Dir      string `json:"dir"`
	State    string `json:"state"`
	Err      string `json:"err,omitempty"`
	Count    int    `json:"count"`
	Total    int64  `json:"total"`
	Finished int64  `json:"finished"`
	Path     string `json:"path,omitempty"`
}

type disk struct {
	Settings Settings         `json:"settings"`
	Peers    map[string]*Peer `json:"peers"`
	History  []HistoryItem    `json:"history"`
	Log      []LogEntry       `json:"log"`
}

func writeAtomic(p string, b []byte) error {
	t, err := os.CreateTemp(filepath.Dir(p), ".mgc-*")
	if err != nil {
		return err
	}
	defer os.Remove(t.Name())
	if err = t.Chmod(0o600); err == nil {
		_, err = t.Write(b)
	}
	if err == nil {
		err = t.Sync()
	}
	if e := t.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(t.Name(), p)
}

func loadDisk(dir string) (*disk, error) {
	d := &disk{}
	p := filepath.Join(dir, "state.json")
	b, err := os.ReadFile(p)
	if err == nil {
		if json.Unmarshal(b, d) != nil {
			// Bozuk dosya silinmez, kenara konur
			_ = os.Rename(p, p+".bozuk-"+time.Now().Format("20060102150405"))
			d = &disk{}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if d.Peers == nil {
		d.Peers = map[string]*Peer{}
	}
	for id, p := range d.Peers {
		if p == nil || !validID(id) {
			delete(d.Peers, id)
			continue
		}
		p.ID = id
		def := defaultPerms()
		for k := range def {
			if v, ok := p.Perms[k]; ok {
				def[k] = v
			} else {
				def[k] = false // sonradan eklenen izin eski cihazlarda kapalı gelir
			}
		}
		p.Perms = def
	}
	if d.Settings.NotifApps == nil {
		d.Settings.NotifApps = map[string]NotifApp{}
	}
	return d, nil
}

// cleanLabel ağdan gelen adları gösterime uygun hâle getirir.
func cleanLabel(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || (r >= 0x80 && r < 0xa0) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	r := []rune(strings.TrimSpace(s))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}
