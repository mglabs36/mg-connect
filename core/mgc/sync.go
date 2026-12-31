package mgc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Klasör eşitleme iki yönlüdür ve hiçbir zaman dosya silmez. Bir tarafta silinen dosya diğer tarafta durur
// ama geri de getirilmez. İki tarafta birden değişen dosyanın eskisi "çakışma" adıyla saklanır.

type syncFile struct {
	Path string `json:"p"`
	Size int64  `json:"s"`
	Time int64  `json:"m"`
	Hash string `json:"h"`
}

type syncIndex struct {
	Files []syncFile `json:"files"`
	Reply bool       `json:"reply"`
}

type hashEntry struct {
	size, mtime int64
	sum         string
}

type syncState struct {
	base    map[string]string // son eşitlemede iki tarafta da aynı olan içerik
	pending map[string]string // istediğimiz dosyalar: yol -> beklenen özet
	asked   time.Time         // son isteme
	retry   int               // başarısız turdan sonra yapılan yeni denemeler
	again   bool
	last    int64
	sig     string
	busy    bool
	err     string
}

type SyncView struct {
	Last    int64  `json:"last"`
	Pending int    `json:"pending"`
	Busy    bool   `json:"busy"`
	Err     string `json:"err,omitempty"`
}

const maxSync = 20000

func (c *Core) syncViewL(dev string) *SyncView {
	s := c.syncs[dev]
	if s == nil {
		return nil
	}
	return &SyncView{s.last, len(s.pending), s.busy, s.err}
}

func (c *Core) syncFile(dev string) string {
	return filepath.Join(c.cfg.DataDir, "sync-"+dev[:20]+".json")
}

func (c *Core) syncStateL(dev string) *syncState {
	s := c.syncs[dev]
	if s == nil {
		s = &syncState{base: map[string]string{}, pending: map[string]string{}}
		if b, err := os.ReadFile(c.syncFile(dev)); err == nil {
			json.Unmarshal(b, &s.base)
		}
		if s.base == nil {
			s.base = map[string]string{}
		}
		c.syncs[dev] = s
	}
	return s
}

func forgetSync(dir string) {
	l, _ := filepath.Glob(filepath.Join(dir, "sync-*.json"))
	for _, f := range l {
		os.Remove(f)
	}
}

// syncMovedL eşitleme klasörü değişince çağrılır. Eski klasörün kaydı kalırsa yeni klasörde olmayan dosyalar silinmiş sayılırdı.
func (c *Core) syncMovedL() {
	forgetSync(c.cfg.DataDir)
	for _, s := range c.syncs {
		s.base, s.pending, s.sig = map[string]string{}, map[string]string{}, ""
	}
	for id := range c.conns {
		if c.allowedL(id, PermSync) {
			c.bg(func() { c.syncNow(id, true, true) })
		}
	}
}

// dropStaleL istenip hiç gelmeyen dosyaları yeniden istenebilir yapar. Süren bir aktarımdakilere dokunmaz.
func (c *Core) dropStaleL(dev string, s *syncState) {
	if len(s.pending) == 0 || time.Since(s.asked) < 30*time.Second {
		return
	}
	live := map[string]bool{}
	for _, t := range c.transfers {
		if t.Device == dev && t.Dir == "in" && t.Kind == "sync" && !t.final() {
			for _, f := range t.Files {
				live[f.Path] = true
			}
		}
	}
	for p := range s.pending {
		if !live[p] {
			delete(s.pending, p)
			s.again = true
		}
	}
}

func fileHash(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (c *Core) scan(root string) ([]syncFile, string, error) {
	if !filepath.IsAbs(root) {
		return nil, "", errors.New("Eşitleme klasörü seçilmemiş")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, "", errors.New("Eşitleme klasörü açılamadı")
	}
	l := []syncFile{}
	sig := sha256.New()
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if e.Name() == partsName {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if s, err := safeRel(rel); !e.Type().IsRegular() || err != nil || s != rel || strings.HasSuffix(rel, ".mgc-tmp") {
			return nil // karşı platformda aynı adla var olamayacak dosya eşitlenmez
		}
		i, err := e.Info()
		if errors.Is(err, os.ErrNotExist) {
			return nil
		} else if err != nil {
			return err
		}
		if len(l) >= maxSync {
			return errors.New("Eşitleme klasöründe 20.000'den fazla dosya var")
		}
		f := syncFile{Path: rel, Size: i.Size(), Time: i.ModTime().UnixMilli()}
		c.mu.Lock()
		h, ok := c.hashes[p]
		c.mu.Unlock()
		if !ok || h.size != f.Size || h.mtime != f.Time {
			s, err := fileHash(p)
			if err != nil {
				return nil // o an kilitli ya da silinmiş, sonraki turda denenir
			}
			h = hashEntry{f.Size, f.Time, s}
			c.mu.Lock()
			c.hashes[p] = h
			c.mu.Unlock()
		}
		f.Hash = h.sum
		fmt.Fprintf(sig, "%s|%s\n", f.Path, f.Hash)
		l = append(l, f)
		return nil
	})
	return l, hex.EncodeToString(sig.Sum(nil)), err
}

// syncNow listemizi gönderir, karşı taraf da kendi listesiyle yanıt verir.
func (c *Core) syncNow(dev string, reply, force bool) error {
	c.mu.Lock()
	if !c.allowedL(dev, PermSync) {
		c.mu.Unlock()
		return errors.New("Bu cihaz için klasör eşitleme kapalı")
	}
	if c.conns[dev] == nil {
		c.mu.Unlock()
		return errOffline
	}
	s, root := c.syncStateL(dev), c.d.Settings.SyncDir
	if s.busy {
		c.mu.Unlock()
		return nil
	}
	s.busy = true
	c.mu.Unlock()
	l, sig, err := c.scan(root)
	c.mu.Lock()
	s.busy = false
	s.err = ""
	if err != nil {
		s.err = err.Error()
	}
	same := s.sig == sig
	if err == nil {
		s.sig = sig
	}
	c.mu.Unlock()
	c.touch()
	if err != nil {
		return err
	}
	if same && !force {
		return nil
	}
	c.sendTo(dev, newMsg("sync.index", "", syncIndex{l, reply}))
	return nil
}

func (c *Core) syncOnConnect(dev string) {
	if c.allowed(dev, PermSync) {
		c.mu.Lock()
		s := c.syncStateL(dev)
		s.asked, s.retry = time.Time{}, 0
		c.dropStaleL(dev, s)
		s.again = false
		c.mu.Unlock()
		c.bg(func() { c.syncNow(dev, true, true) })
	}
}

func (c *Core) syncScan() {
	c.mu.Lock()
	l := map[string]bool{}
	for id := range c.conns {
		if c.allowedL(id, PermSync) {
			s := c.syncStateL(id)
			c.dropStaleL(id, s)
			// Eksik kalan dosya varsa karşı tarafın listesi yeniden istenir, bitmeyen bir hatada sonsuza dek denenmez
			l[id] = s.again && s.retry < 5
			if l[id] {
				s.again = false
				s.retry++
			}
		}
	}
	c.mu.Unlock()
	for id, again := range l {
		c.bg(func() { c.syncNow(id, again, again) })
	}
}

func (c *Core) onSyncIndex(k *conn, m Msg) {
	var x syncIndex
	if json.Unmarshal(m.D, &x) != nil || len(x.Files) > maxSync {
		return
	}
	c.mu.Lock()
	if !c.allowedL(k.id, PermSync) {
		c.mu.Unlock()
		return
	}
	s, root := c.syncStateL(k.id), c.d.Settings.SyncDir
	c.mu.Unlock()
	local, _, err := c.scan(root)
	if err != nil {
		c.mu.Lock()
		s.err = err.Error()
		c.mu.Unlock()
		c.touch()
		return
	}
	mine := map[string]syncFile{}
	for _, f := range local {
		mine[f.Path] = f
	}
	want := []string{}
	c.mu.Lock()
	for _, f := range x.Files {
		if p, err := safeRel(f.Path); err != nil || p != f.Path || len(f.Hash) != 64 || f.Size < 0 {
			continue
		}
		base := s.base[f.Path]
		have, ok := mine[f.Path]
		switch {
		case ok && have.Hash == f.Hash:
			s.base[f.Path] = f.Hash
			continue
		case !ok && base == f.Hash: // burada silinmiş, geri getirilmez
			continue
		case !ok, have.Hash == base: // yeni ya da yalnızca karşıda değişmiş
		case f.Hash == base: // yalnızca burada değişmiş, karşı taraf isteyecek
			continue
		default: // iki tarafta da değişmiş: yeni olan kazanır, eskisi kopya olarak kalır
			if f.Time < have.Time || f.Time == have.Time && c.idn.id < k.id {
				continue
			}
		}
		if s.pending[f.Path] != f.Hash {
			want = append(want, f.Path)
			s.pending[f.Path] = f.Hash
		}
	}
	s.last = time.Now().Unix()
	s.err = ""
	c.saveSyncL(k.id, s)
	c.mu.Unlock()
	if len(want) > 0 {
		c.mu.Lock()
		s.asked = time.Now()
		c.mu.Unlock()
		k.send(newMsg("sync.pull", "", want))
	}
	if x.Reply {
		c.bg(func() { c.syncNow(k.id, false, true) })
	}
	c.touch()
}

func (c *Core) saveSyncL(dev string, s *syncState) {
	if b, err := json.Marshal(s.base); err == nil {
		writeAtomic(c.syncFile(dev), b)
	}
}

func (c *Core) onSyncPull(k *conn, m Msg) {
	var want []string
	if json.Unmarshal(m.D, &want) != nil || len(want) == 0 || len(want) > maxSync {
		return
	}
	c.mu.Lock()
	ok, root := c.allowedL(k.id, PermSync), c.d.Settings.SyncDir
	c.mu.Unlock()
	if !ok || !filepath.IsAbs(root) {
		return
	}
	var files []FileItem
	var src []source
	for _, w := range want {
		p, err := safeRel(w)
		if err != nil || p != w {
			continue
		}
		full, err := target(root, p, false)
		if err != nil {
			continue
		}
		st, err := os.Lstat(full)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		files = append(files, FileItem{p, st.Size(), st.ModTime().UnixMilli()})
		src = append(src, source{path: full})
	}
	if len(files) > 0 {
		c.offer(k.id, "sync", files, src)
	}
}

// acceptSyncL yalnızca bizim istediğimiz dosyaları kabul eder.
func (c *Core) acceptSyncL(t *Transfer) bool {
	if !c.allowedL(t.Device, PermSync) {
		return false
	}
	s, root := c.syncStateL(t.Device), c.d.Settings.SyncDir
	for _, f := range t.Files {
		if s.pending[f.Path] == "" {
			return false
		}
	}
	name := "cihaz"
	if p := c.d.Peers[t.Device]; p != nil {
		name = p.Name
	}
	// Önce ayrı klasöre iner, sonra yerelde değişmiş dosyayı ezmeden yerine konur
	t.target, t.policy = filepath.Join(root, partsName, "gelen-"+t.ID[:8]), "overwrite"
	t.onFile = func(i int, got, sum string) {
		f := t.Files[i]
		full, err := target(root, f.Path, true)
		if err != nil {
			os.Remove(got)
			return
		}
		c.mu.Lock()
		base := s.base[f.Path]
		c.mu.Unlock()
		if st, err := os.Lstat(full); err == nil {
			if cur, err := fileHash(full); !st.Mode().IsRegular() || err == nil && cur != base && cur != sum {
				ext := path.Ext(full)
				cp := fmt.Sprintf("%s (çakışma %s %s)%s", strings.TrimSuffix(full, ext), strings.ReplaceAll(name, "/", "_"), time.Now().Format("2006-01-02 15.04.05"), ext)
				if os.Rename(full, cp) != nil {
					os.Remove(got)
					return
				}
			}
		}
		if moveFile(got, full) == nil {
			c.mu.Lock()
			s.base[f.Path] = sum
			c.mu.Unlock()
		}
	}
	dir := t.target
	go func() {
		for {
			time.Sleep(500 * time.Millisecond)
			c.mu.Lock()
			end := t.final() || c.ctx.Err() != nil
			if end {
				for _, f := range t.Files {
					delete(s.pending, f.Path)
				}
				if t.State == "done" {
					s.retry = 0
				} else {
					s.again = true
				}
				s.last = time.Now().Unix()
				c.saveSyncL(t.Device, s)
			}
			c.mu.Unlock()
			if end {
				os.RemoveAll(dir)
				c.touch()
				return
			}
		}
	}()
	return true
}
