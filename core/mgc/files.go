package mgc

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// safeRel ağdan gelen dosya yolunu denetler. Hedef klasörün dışına çıkabilecek hiçbir yol geçmez.
func safeRel(p string) (string, error) {
	if p == "" || len(p) > 2048 || !utf8.ValidString(p) || strings.ContainsRune(p, 0) || strings.HasPrefix(p, "/") {
		return "", errors.New("geçersiz dosya yolu")
	}
	parts := strings.Split(p, "/")
	if len(parts) > 40 {
		return "", errors.New("klasör çok derin")
	}
	for i, s := range parts {
		if s == "" || s == "." || s == ".." {
			return "", errors.New("geçersiz dosya yolu")
		}
		s = strings.Map(func(r rune) rune {
			if r < 32 || r == 127 || strings.ContainsRune(`\:*?"<>|`, r) {
				return '_'
			}
			return r
		}, s)
		s = strings.TrimRight(s, " .")
		if s == "" {
			s = "_"
		}
		if s == partsName {
			return "", errors.New("ayrılmış ad")
		}
		if ext := path.Ext(s); len(s) > 200 {
			if len(ext) > 20 {
				ext = ""
			}
			b := s[:200-len(ext)]
			for !utf8.ValidString(b) {
				b = b[:len(b)-1]
			}
			s = b + ext
		}
		parts[i] = s
	}
	return path.Join(parts...), nil
}

const partsName = ".mgconnect-parts"

// target, kök içindeki gerçek yolu verir. Ara klasörlerden biri sembolik bağsa reddeder.
func target(root, rel string, mk bool) (string, error) {
	cur := root
	parts := strings.Split(rel, "/")
	for _, s := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, s)
		st, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			if !mk {
				return filepath.Join(root, filepath.FromSlash(rel)), nil
			}
			if err = os.Mkdir(cur, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
				return "", err
			}
			st, err = os.Lstat(cur)
		}
		if err != nil {
			return "", err
		}
		if !st.IsDir() {
			return "", fmt.Errorf("%s bir klasör değil", s)
		}
	}
	return filepath.Join(cur, parts[len(parts)-1]), nil
}

// place tamamlanan dosyayı yerine koyar. rename var olanın yanına "ad (1)" yazar.
func place(part, dst, policy string) (string, error) {
	if policy == "overwrite" {
		if st, err := os.Lstat(dst); err == nil && st.IsDir() {
			return "", errors.New("aynı adda bir klasör var")
		}
		return dst, moveFile(part, dst)
	}
	ext := filepath.Ext(dst)
	base := strings.TrimSuffix(dst, ext)
	for i := 0; i < 10000; i++ {
		p := dst
		if i > 0 {
			p = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		// O_EXCL adı ayırır, böylece aynı anda biten iki dosya birbirini ezmez
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		f.Close()
		if err = moveFile(part, p); err != nil {
			os.Remove(p)
		}
		return p, err
	}
	return "", errors.New("boş ad bulunamadı")
}

func moveFile(a, b string) error {
	err := os.Rename(a, b)
	if err == nil {
		return nil
	}
	// Farklı disk: kopyala, sonra eskisini sil
	in, e := os.Open(a)
	if e != nil {
		return err
	}
	defer in.Close()
	t := b + ".mgc-tmp"
	out, e := os.OpenFile(t, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if e != nil {
		return e
	}
	_, e = out.ReadFrom(in)
	if e2 := out.Close(); e == nil {
		e = e2
	}
	if e == nil {
		e = os.Rename(t, b)
	}
	if e != nil {
		os.Remove(t)
		return e
	}
	return os.Remove(a)
}

func (c *Core) partsDir(target string) (string, error) {
	d := c.cfg.PartsDir
	if d == "" {
		d = filepath.Join(target, partsName)
	}
	return d, os.MkdirAll(d, 0o700)
}

// Yarım dosyanın adı gönderene ve dosyanın kendisine bağlıdır. Uygulama yeniden başlasa da aynı dosya kaldığı yerden sürer.
func partName(dev string, f FileItem) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%d", dev, f.Path, f.Size, f.MTime)))
	return hex.EncodeToString(h[:16]) + ".part"
}

func (c *Core) cleanParts() {
	dirs := []string{c.cfg.PartsDir, filepath.Join(c.d.Settings.DownloadDir, partsName), filepath.Join(c.d.Settings.SyncDir, partsName)}
	for _, d := range dirs {
		if !filepath.IsAbs(d) {
			continue
		}
		es, _ := os.ReadDir(d)
		for _, e := range es {
			if i, err := e.Info(); err == nil && strings.HasSuffix(e.Name(), ".part") && time.Since(i.ModTime()) > 7*24*time.Hour {
				os.Remove(filepath.Join(d, e.Name()))
			}
		}
	}
}

type SendItem struct {
	Path string `json:"path"`
	FD   *int   `json:"fd"` // Android içerik sağlayıcısından gelen açık dosya; sahipliği çekirdeğe geçer
	Name string `json:"name"`
	Size int64  `json:"size"`
	Time int64  `json:"mtime"`
}

type source struct {
	path string
	file *os.File
}

const maxFiles = 50000

// collect gönderilecekleri açar: klasörler içindekilerle birlikte listelenir, sembolik bağlar atlanır.
func collect(items []SendItem) (files []FileItem, src []source, err error) {
	names := map[string]int{}
	defer func() {
		if err != nil {
			closeSources(src)
		}
	}()
	uniq := func(n string) string {
		k := names[n]
		names[n]++
		if k == 0 {
			return n
		}
		e := path.Ext(n)
		return fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(n, e), k, e)
	}
	add := func(f FileItem, s source) error {
		if len(files) >= maxFiles {
			return errors.New("tek seferde en çok 50.000 dosya gönderilebilir")
		}
		files, src = append(files, f), append(src, s)
		return nil
	}
	for i, it := range items {
		if it.FD != nil {
			f := os.NewFile(uintptr(*it.FD), it.Name)
			if f == nil {
				err = errors.New("dosya açılamadı")
				return
			}
			src = append(src, source{file: f}) // hata olursa kapansın
			src = src[:len(src)-1]
			size := it.Size
			if st, e := f.Stat(); e == nil && st.Mode().IsRegular() {
				size = st.Size()
			}
			n := strings.ReplaceAll(it.Name, "/", "_")
			if n == "" {
				n = fmt.Sprintf("dosya-%d", i+1)
			}
			if err = add(FileItem{Path: uniq(n), Size: size, MTime: it.Time}, source{file: f}); err != nil {
				f.Close()
				return
			}
			continue
		}
		root := filepath.Clean(it.Path)
		st, e := os.Stat(root)
		if e != nil {
			err = fmt.Errorf("%s okunamadı", filepath.Base(root))
			return
		}
		base := it.Name
		if base == "" {
			base = filepath.Base(root)
		}
		base = uniq(base)
		if !st.IsDir() {
			if !st.Mode().IsRegular() {
				err = fmt.Errorf("%s normal bir dosya değil", base)
				return
			}
			if err = add(FileItem{Path: base, Size: st.Size(), MTime: st.ModTime().UnixMilli()}, source{path: root}); err != nil {
				return
			}
			continue
		}
		err = filepath.WalkDir(root, func(p string, e fs.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			if e.IsDir() && e.Name() == partsName {
				return filepath.SkipDir
			}
			if !e.Type().IsRegular() {
				return nil
			}
			inf, werr := e.Info()
			if werr != nil {
				return werr
			}
			rel, _ := filepath.Rel(root, p)
			return add(FileItem{Path: base + "/" + filepath.ToSlash(rel), Size: inf.Size(), MTime: inf.ModTime().UnixMilli()}, source{path: p})
		})
		if err != nil {
			return
		}
	}
	if len(files) == 0 {
		err = errors.New("gönderilecek dosya yok")
	}
	return
}

func closeSources(s []source) {
	for _, x := range s {
		if x.file != nil {
			x.file.Close()
		}
	}
}
