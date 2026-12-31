package mgc

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	hashpkg "hash"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type FileItem struct {
	Path  string `json:"p"`
	Size  int64  `json:"s"`
	MTime int64  `json:"m"` // milisaniye
}

// Durumlar: offered (yanıt bekleniyor), queued, active, paused, waiting (bağlantı bekleniyor), done, failed, cancelled, rejected
type Transfer struct {
	ID, Device, Dir, Kind, State, Err string
	Files                             []FileItem
	Total                             int64
	src                               []source
	ok                                []bool // tamamlanan dosyalar
	bad                               map[int]string
	skip                              []bool
	base                              int64 // tamamlananların toplamı
	cur                               atomic.Int64
	speed                             float64
	lastDone                          int64
	created                           time.Time
	policy, target                    string
	lastPath                          string
	net                               net.Conn
	gen                               int
	fails                             int
	progressAt                        int64
	curName                           string
	onFile                            func(i int, path, sum string)
	prompt                            *Prompt
	sums                              map[int]string // gönderilen içeriklerin özeti, eşitleme için
}

type TransferView struct {
	ID      string  `json:"id"`
	Device  string  `json:"device"`
	Peer    string  `json:"peer"`
	Dir     string  `json:"dir"`
	Kind    string  `json:"kind"`
	State   string  `json:"state"`
	Err     string  `json:"err,omitempty"`
	Name    string  `json:"name"`
	Current string  `json:"current"`
	Count   int     `json:"count"`
	DoneN   int     `json:"doneCount"`
	Total   int64   `json:"total"`
	Done    int64   `json:"done"`
	Speed   float64 `json:"speed"`
	ETA     float64 `json:"eta"` // saniye, bilinmiyorsa -1
}

func (t *Transfer) final() bool {
	switch t.State {
	case "done", "failed", "cancelled", "rejected":
		return true
	}
	return false
}

func (t *Transfer) title() string {
	n := t.Files[0].Path
	top, _, dir := strings.Cut(n, "/")
	same := true
	for _, f := range t.Files {
		if f.Path != top && !strings.HasPrefix(f.Path, top+"/") {
			same = false
			break
		}
	}
	if len(t.Files) == 1 {
		return filepath.Base(n)
	}
	if dir && same {
		return top
	}
	return fmt.Sprintf("%s ve %d dosya daha", filepath.Base(n), len(t.Files)-1)
}

func (t *Transfer) done() int64 { return min(t.base+t.cur.Load(), t.Total) }

func (t *Transfer) dropConn() {
	if t.net != nil {
		t.net.Close()
		t.net = nil
	}
}

func (t *Transfer) viewL(c *Core) TransferView {
	v := TransferView{ID: t.ID, Device: t.Device, Dir: t.Dir, Kind: t.Kind, State: t.State, Err: t.Err, Name: t.title(), Current: t.curName,
		Count: len(t.Files), Total: t.Total, Done: t.done(), ETA: -1}
	if p := c.d.Peers[t.Device]; p != nil {
		v.Peer = p.Name
	}
	for _, o := range t.ok {
		if o {
			v.DoneN++
		}
	}
	if t.State == "active" {
		v.Speed = t.speed
		if t.speed > 1 {
			v.ETA = float64(t.Total-v.Done) / t.speed
		}
	}
	return v
}

// progressLoop yalnızca aktarım sürerken çalışır, boştayken bir değişiklik olana kadar uyur.
func (c *Core) progressLoop() {
	last := time.Now()
	busy := false
	for {
		if busy {
			select {
			case <-c.ctx.Done():
				return
			case <-time.After(250 * time.Millisecond):
			}
		} else {
			select {
			case <-c.ctx.Done():
				return
			case <-c.prog:
			}
		}
		now := time.Now()
		dt := now.Sub(last).Seconds()
		if !busy {
			dt = 0
		}
		last = now
		c.mu.Lock()
		busy = false
		for _, t := range c.transfers {
			if t.State != "active" {
				t.speed, t.lastDone = 0, t.done()
				continue
			}
			busy = true
			if dt <= 0 {
				t.lastDone = t.done()
				continue
			}
			d := t.done()
			v := max(float64(d-t.lastDone)/dt, 0)
			t.lastDone = d
			if t.speed == 0 {
				t.speed = v
			} else {
				t.speed = t.speed*0.8 + v*0.2
			}
		}
		c.mu.Unlock()
		if busy && dt > 0 {
			c.touch()
		}
	}
}

// ---- gönderme ----

type offer struct {
	Kind  string     `json:"kind"`
	Files []FileItem `json:"files"`
}

func (c *Core) sendFiles(dev string, items []SendItem) (string, error) {
	c.mu.Lock()
	k, p := c.conns[dev], c.d.Peers[dev]
	c.mu.Unlock()
	if k == nil || p == nil {
		for _, i := range items {
			if i.FD != nil {
				if f := os.NewFile(uintptr(*i.FD), ""); f != nil {
					f.Close()
				}
			}
		}
		return "", errOffline
	}
	files, src, err := collect(items)
	if err != nil {
		return "", err
	}
	return c.offer(dev, "files", files, src), nil
}

func (c *Core) offer(dev, kind string, files []FileItem, src []source) string {
	t := &Transfer{ID: randID(), Device: dev, Dir: "out", Kind: kind, State: "offered", Files: files, src: src, created: time.Now()}
	t.init()
	c.mu.Lock()
	c.transfers[t.ID] = t
	c.order = append(c.order, t.ID)
	c.mu.Unlock()
	c.sendTo(dev, newMsg("offer", t.ID, offer{kind, files}))
	c.touch()
	return t.ID
}

func (t *Transfer) init() {
	t.ok, t.skip, t.bad = make([]bool, len(t.Files)), make([]bool, len(t.Files)), map[int]string{}
	for _, f := range t.Files {
		t.Total += f.Size
	}
}

const maxActive = 2

func (c *Core) scheduleL() {
	n := 0
	for _, t := range c.transfers {
		if t.Dir == "out" && t.State == "active" {
			n++
		}
	}
	for _, id := range c.order {
		t := c.transfers[id]
		if t == nil || t.Dir != "out" || t.State != "queued" || c.conns[t.Device] == nil {
			continue
		}
		if n >= maxActive {
			return
		}
		n++
		t.State = "active"
		t.gen++
		g := t.gen
		c.bg(func() { c.runSend(t, g) })
	}
	c.touch()
}

type fileReq struct {
	I   int    `json:"i"`
	Off int64  `json:"o"`
	End string `json:"end,omitempty"` // done ya da failed
	Err string `json:"err,omitempty"`
}

type fileHead struct {
	Err string `json:"err,omitempty"`
}

type fileSum struct {
	Sum []byte `json:"sum"`
}

func (c *Core) runSend(t *Transfer, gen int) {
	n, err := c.dataConn(t.Device, "file", t.ID)
	if err == nil {
		c.mu.Lock()
		if t.gen != gen || t.State != "active" {
			c.mu.Unlock()
			n.Close()
			return
		}
		t.net = n
		c.mu.Unlock()
		err = c.sendLoop(t, gen, n)
		n.Close()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if t.gen != gen || t.State != "active" {
		return
	}
	t.net = nil
	if d := t.done(); d > t.progressAt {
		t.progressAt, t.fails = d, 0 // ilerleme varsa deneme hakkı yenilenir
	}
	t.cur.Store(0)
	var fin *finished
	if errors.As(err, &fin) {
		if fin.err == errUnknown {
			t.State = "offered" // karşı taraf yeniden başlamış: baştan sorulur, yarım dosya durduğu için kaldığı yerden sürer
			t.base, t.ok = 0, make([]bool, len(t.Files))
			c.sendTo2L(t.Device, newMsg("offer", t.ID, offer{t.Kind, t.Files}))
		} else if fin.err != "" {
			c.endTransferL(t, "failed", fin.err)
		} else {
			if t.Kind == "sync" && c.allowedL(t.Device, PermSync) {
				s := c.syncStateL(t.Device) // iki taraf da artık bu içeriği biliyor
				for i, sum := range t.sums {
					s.base[t.Files[i].Path] = sum
				}
				c.saveSyncL(t.Device, s)
			}
			c.endTransferL(t, "done", "")
		}
		c.scheduleL()
		return
	}
	c.stalledL(t)
}

const errUnknown = "unknown"

type finished struct{ err string }

func (f *finished) Error() string { return "bitti " + f.err }

func (c *Core) sendTo2L(dev string, m Msg) {
	if k := c.conns[dev]; k != nil {
		k.send(m)
	}
}

// stalledL kopan aktarımı bekletir. Cihaz hâlâ bağlıysa kısa süre sonra yeniden dener.
func (c *Core) stalledL(t *Transfer) {
	t.State = "waiting"
	t.fails++
	if t.fails > 8 {
		c.sendTo2L(t.Device, newMsg("t.fail", t.ID, map[string]string{"err": "Bağlantı tekrar tekrar kesildi"}))
		c.endTransferL(t, "failed", "Bağlantı tekrar tekrar kesildi")
		c.scheduleL()
		return
	}
	if t.Dir == "out" && c.conns[t.Device] != nil {
		g := t.gen
		time.AfterFunc(time.Duration(t.fails)*400*time.Millisecond, func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if t.State == "waiting" && t.gen == g && c.conns[t.Device] != nil && c.ctx.Err() == nil {
				t.State = "queued"
				c.scheduleL()
			}
		})
	}
	c.touch()
}

const dataIdle = 30 * time.Second

func (c *Core) sendLoop(t *Transfer, gen int, n net.Conn) error {
	buf := make([]byte, 4+chunkSize)
	r := bufio.NewReader(n)
	for {
		n.SetReadDeadline(time.Now().Add(2 * time.Minute)) // karşı taraf büyük dosyanın özetini hesaplıyor olabilir
		var q fileReq
		if err := readFrame(r, 4096, &q); err != nil {
			return err
		}
		if q.End != "" {
			c.mu.Lock()
			if q.End == "done" {
				t.base = t.Total
			}
			c.mu.Unlock()
			return &finished{cleanLabel(q.Err, 200)}
		}
		if q.I < 0 || q.I >= len(t.Files) || q.Off < 0 || q.Off > t.Files[q.I].Size {
			return errors.New("geçersiz istek")
		}
		f := t.Files[q.I]
		c.mu.Lock()
		if t.src == nil { // bu arada iptal edilmiş
			c.mu.Unlock()
			return errOffline
		}
		t.curName = f.Path
		src := t.src[q.I]
		c.mu.Unlock()
		if err := c.sendOne(t, q.I, src, f, q.Off, n, buf); err != nil {
			return err
		}
		c.mu.Lock()
		if !t.ok[q.I] {
			t.ok[q.I] = true
			t.base += f.Size
		}
		t.cur.Store(0)
		c.mu.Unlock()
	}
}

func (c *Core) sendOne(t *Transfer, i int, s source, f FileItem, off int64, n net.Conn, buf []byte) error {
	n.SetWriteDeadline(time.Now().Add(dataIdle))
	fail := func(m string) error { return writeFrame(n, fileHead{m}) }
	file := s.file
	if file == nil {
		var err error
		if file, err = os.Open(s.path); err != nil {
			return fail("dosya okunamadı")
		}
		defer file.Close()
		if st, err := file.Stat(); err != nil || st.Size() != f.Size || st.ModTime().UnixMilli() != f.MTime {
			return fail("dosya gönderilirken değişti")
		}
	}
	h := sha256.New()
	rd := io.NewSectionReader(file, 0, f.Size)
	if off > 0 {
		if _, err := io.CopyBuffer(struct{ io.Writer }{h}, io.LimitReader(rd, off), buf); err != nil {
			return fail("dosya okunamadı")
		}
	}
	if err := writeFrame(n, fileHead{}); err != nil {
		return err
	}
	t.cur.Store(off)
	for left := f.Size - off; left > 0; {
		m, err := io.ReadFull(rd, buf[4:4+min(left, chunkSize)])
		if err != nil {
			n.Write([]byte{0xff, 0xff, 0xff, 0xff})
			return err
		}
		h.Write(buf[4 : 4+m])
		n.SetWriteDeadline(time.Now().Add(dataIdle))
		if err := writeChunk(n, buf, m); err != nil {
			return err
		}
		left -= int64(m)
		t.cur.Add(int64(m))
	}
	n.SetWriteDeadline(time.Now().Add(dataIdle))
	if err := writeChunk(n, buf, 0); err != nil {
		return err
	}
	sum := h.Sum(nil)
	if t.Kind == "sync" {
		c.mu.Lock()
		if t.sums == nil {
			t.sums = map[int]string{}
		}
		t.sums[i] = hex.EncodeToString(sum)
		c.mu.Unlock()
	}
	return writeFrame(n, fileSum{sum})
}

// ---- alma ----

func (c *Core) onOffer(k *conn, m Msg) {
	reject := func(why string) { k.send(newMsg("offer.no", m.I, map[string]string{"err": why})) }
	var o offer
	if len(m.I) != 32 || json.Unmarshal(m.D, &o) != nil || len(o.Files) == 0 || len(o.Files) > maxFiles {
		return
	}
	t := &Transfer{ID: m.I, Device: k.id, Dir: "in", Kind: o.Kind, State: "offered", created: time.Now()}
	seen := map[string]bool{}
	for _, f := range o.Files {
		p, err := safeRel(f.Path)
		if err != nil || f.Size < 0 || f.Size > 1<<50 || seen[p] {
			reject("Dosya listesi geçersiz")
			return
		}
		seen[p] = true
		f.Path = p
		t.Files = append(t.Files, f)
	}
	t.init()
	c.mu.Lock()
	defer c.mu.Unlock()
	if old := c.transfers[t.ID]; old != nil {
		// Bağlantı koptuğu için yeniden sorulan teklif
		if old.Device == k.id && old.Dir == "in" && !old.final() && old.State != "offered" {
			k.send(Msg{T: "offer.ok", I: t.ID})
		}
		return
	}
	open := 0
	for _, x := range c.transfers {
		if x.Device == k.id && x.Dir == "in" && !x.final() {
			open++
		}
	}
	if open >= 50 {
		reject("Çok fazla bekleyen aktarım var")
		return
	}
	p := c.d.Peers[k.id]
	if o.Kind == "sync" {
		if !c.acceptSyncL(t) {
			reject("Eşitleme bu cihazda kapalı")
			return
		}
		c.acceptL(t)
		return
	}
	t.Kind = "files"
	if !p.Perms[PermFiles] {
		reject("Bu cihaz sizden dosya kabul etmiyor")
		return
	}
	t.target, t.policy = c.d.Settings.DownloadDir, "rename"
	c.transfers[t.ID] = t
	c.order = append(c.order, t.ID)
	c.touch()
	if ruleOK(p.Rules, t) {
		if err := c.acceptL(t); err != nil {
			c.refuseL(t, err.Error())
		}
		return
	}
	pr := &Prompt{Kind: "files", Device: k.id, Name: p.Name, OS: p.OS, Text: t.title(), Count: len(t.Files), Total: t.Total, Dir: t.target}
	for i, f := range t.Files {
		if i < 5 {
			pr.Files = append(pr.Files, f.Path)
		}
		if len(pr.Conflicts) < 20 {
			if d, err := target(t.target, f.Path, false); err == nil {
				if _, err := os.Lstat(d); err == nil {
					pr.Conflicts = append(pr.Conflicts, f.Path)
				}
			}
		}
	}
	pr.answer = func(a Answer) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if t.State != "offered" {
			return
		}
		c.dropPromptL(pr)
		t.prompt = nil
		if !a.OK {
			c.refuseL(t, "")
			return
		}
		if a.Policy == "overwrite" || a.Policy == "skip" {
			t.policy = a.Policy
		}
		if a.Dir != "" {
			t.target = a.Dir
		}
		if err := c.acceptL(t); err != nil {
			c.refuseL(t, err.Error())
		}
	}
	t.prompt = pr
	c.addPromptL(pr)
}

func ruleOK(r Rules, t *Transfer) bool {
	if !r.Auto || r.MaxMB > 0 && t.Total > r.MaxMB<<20 {
		return false
	}
	if len(r.Exts) == 0 {
		return true
	}
	for _, f := range t.Files {
		ok := false
		for _, e := range r.Exts {
			ok = ok || strings.EqualFold(strings.TrimPrefix(filepath.Ext(f.Path), "."), strings.TrimPrefix(e, "."))
		}
		if !ok {
			return false
		}
	}
	return true
}

func (c *Core) refuseL(t *Transfer, why string) {
	c.sendTo2L(t.Device, newMsg("offer.no", t.ID, map[string]string{"err": why}))
	if why != "" {
		c.endTransferL(t, "failed", why)
	} else {
		c.endTransferL(t, "rejected", "")
	}
}

func (c *Core) acceptL(t *Transfer) error {
	if !filepath.IsAbs(t.target) {
		return errors.New("Hedef klasör geçersiz")
	}
	if err := os.MkdirAll(t.target, 0o755); err != nil {
		return errors.New("Hedef klasör açılamadı")
	}
	if _, err := c.partsDir(t.target); err != nil {
		return errors.New("Hedef klasöre yazılamıyor")
	}
	if free, _, ok := freeSpace(t.target); ok && free < t.Total+64<<20 {
		return errors.New("Yeterli boş alan yok")
	}
	if c.transfers[t.ID] == nil {
		c.transfers[t.ID] = t
		c.order = append(c.order, t.ID)
	}
	if t.policy == "skip" {
		for i, f := range t.Files {
			if d, err := target(t.target, f.Path, false); err == nil {
				if _, err := os.Lstat(d); err == nil {
					t.skip[i], t.ok[i] = true, true
					t.base += f.Size
				}
			}
		}
	}
	t.State = "queued"
	c.sendTo2L(t.Device, Msg{T: "offer.ok", I: t.ID})
	c.touch()
	return nil
}

func (c *Core) serveFile(dev, id string, n net.Conn) {
	c.mu.Lock()
	t := c.transfers[id]
	old, past := c.past[dev+id]
	if t == nil || t.Device != dev || t.Dir != "in" || t.State != "queued" && t.State != "waiting" && t.State != "active" {
		c.mu.Unlock()
		q := fileReq{End: "failed", Err: errUnknown}
		if past {
			// Son "bitti" haberi yolda kaybolmuş
			if q.Err = old; old == "" {
				q.End = "done"
			}
		} else if t != nil {
			if t.Device == dev && t.State == "paused" {
				c.sendTo(dev, Msg{T: "t.pause", I: id})
			}
			return
		}
		writeFrame(n, q)
		time.Sleep(200 * time.Millisecond)
		return
	}
	t.dropConn()
	t.gen++
	g := t.gen
	t.State, t.net = "active", n
	c.mu.Unlock()
	c.touch()
	err := c.recvLoop(t, n)
	c.mu.Lock()
	defer c.mu.Unlock()
	if t.gen != g || t.State != "active" {
		return
	}
	t.net = nil
	if d := t.done(); d > t.progressAt {
		t.progressAt, t.fails = d, 0 // ilerleme varsa deneme hakkı yenilenir
	}
	t.cur.Store(0)
	var fin *finished
	if errors.As(err, &fin) {
		q := fileReq{End: "done"}
		st := "done"
		if fin.err != "" {
			st = "failed"
			q = fileReq{End: "failed", Err: fin.err}
		}
		c.endTransferL(t, st, fin.err)
		c.mu.Unlock()
		n.SetWriteDeadline(time.Now().Add(5 * time.Second))
		writeFrame(n, q)
		// Gönderen son mesajı okuyup kapatana dek bekle
		n.SetReadDeadline(time.Now().Add(3 * time.Second))
		n.Read(make([]byte, 1))
		c.mu.Lock()
		return
	}
	c.stalledL(t)
}

const window = 16

type recvJob struct {
	i    int
	off  int64
	part string
}

func (c *Core) recvLoop(t *Transfer, n net.Conn) error {
	parts, err := c.partsDir(t.target)
	if err != nil {
		return &finished{"Hedef klasöre yazılamıyor"}
	}
	retried := map[int]bool{}
	r := bufio.NewReaderSize(n, 64<<10)
	buf := make([]byte, chunkSize)
	for {
		var todo []int
		c.mu.Lock()
		for i := range t.Files {
			if !t.ok[i] && t.bad[i] == "" {
				todo = append(todo, i)
			}
		}
		c.mu.Unlock()
		if len(todo) == 0 {
			break
		}
		// İstekler pencere hâlinde önden gider, çok sayıda küçük dosyada gidiş dönüş beklenmez
		jobs := make(chan recvJob, window)
		stop := make(chan struct{})
		werr := make(chan error, 1)
		go func() {
			defer close(jobs)
			for _, i := range todo {
				j := recvJob{i: i, part: filepath.Join(parts, partName(t.Device, t.Files[i]))}
				if st, err := os.Lstat(j.part); err == nil {
					if !st.Mode().IsRegular() || st.Size() > t.Files[i].Size {
						os.Remove(j.part)
					} else {
						j.off = st.Size()
					}
				}
				n.SetWriteDeadline(time.Now().Add(dataIdle))
				if err := writeFrame(n, fileReq{I: i, Off: j.off}); err != nil {
					werr <- err
					return
				}
				select {
				case jobs <- j:
				case <-stop:
					return
				}
			}
		}()
		for j := range jobs {
			err = c.recvOne(t, j, n, r, buf, retried)
			if err != nil {
				break
			}
		}
		close(stop)
		if err == nil {
			select {
			case err = <-werr:
			default:
			}
		}
		if err != nil {
			n.Close()
			for range jobs {
			}
			return err
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(t.bad) > 0 {
		for _, m := range t.bad {
			if len(t.Files) == 1 {
				return &finished{m}
			}
			return &finished{fmt.Sprintf("%d dosya alınamadı: %s", len(t.bad), m)}
		}
	}
	return &finished{}
}

func (c *Core) recvOne(t *Transfer, j recvJob, n net.Conn, r io.Reader, buf []byte, retried map[int]bool) error {
	f := t.Files[j.i]
	setBad := func(m string) { c.mu.Lock(); t.bad[j.i] = m; c.mu.Unlock() }
	c.mu.Lock()
	t.curName = f.Path
	c.mu.Unlock()
	h := sha256.New()
	out, err := os.OpenFile(j.part, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return &finished{"Dosya yazılamadı"}
	}
	defer out.Close()
	if j.off > 0 {
		if _, err := io.CopyN(struct{ io.Writer }{h}, out, j.off); err != nil {
			return &finished{"Dosya yazılamadı"}
		}
	}
	t.cur.Store(j.off)
	n.SetReadDeadline(time.Now().Add(3 * time.Minute)) // gönderen de baştaki kısmın özetini hesaplıyor
	var hd fileHead
	if err := readFrame(r, 4096, &hd); err != nil {
		return err
	}
	if hd.Err != "" {
		setBad(cleanLabel(hd.Err, 120))
		return nil
	}
	got := j.off
	for {
		n.SetReadDeadline(time.Now().Add(dataIdle))
		m, err := readChunk(r, buf)
		if err != nil {
			return err
		}
		if m == 0 {
			break
		}
		if got += int64(m); got > f.Size {
			os.Remove(j.part)
			return errors.New("beklenenden fazla veri geldi")
		}
		if _, err := out.Write(buf[:m]); err != nil {
			return &finished{"Dosya yazılamadı. Depolama dolmuş olabilir."}
		}
		h.Write(buf[:m])
		t.cur.Add(int64(m))
	}
	var s fileSum
	if err := readFrame(r, 4096, &s); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return &finished{"Dosya yazılamadı"}
	}
	if got != f.Size || !sumOK(h, s.Sum) {
		os.Remove(j.part)
		if retried[j.i] {
			setBad("dosya bozuk geldi")
		}
		retried[j.i] = true // bir kez baştan istenir
		return nil
	}
	dst, err := target(t.target, f.Path, true)
	if err == nil {
		dst, err = place(j.part, dst, t.policy)
	}
	if err != nil {
		setBad("dosya yerine konamadı: " + err.Error())
		return nil
	}
	os.Chmod(dst, 0o644)
	if f.MTime > 0 {
		mt := time.UnixMilli(f.MTime)
		os.Chtimes(dst, mt, mt)
	}
	c.mu.Lock()
	t.ok[j.i] = true
	t.base += f.Size
	t.cur.Store(0)
	t.lastPath = dst
	cb := t.onFile
	c.mu.Unlock()
	if cb != nil {
		cb(j.i, dst, fmt.Sprintf("%x", s.Sum))
	} else {
		c.emit(map[string]any{"type": "file", "transfer": t.ID, "device": t.Device, "path": dst, "name": f.Path, "size": f.Size, "policy": t.policy, "target": t.target})
	}
	return nil
}

func sumOK(h hashpkg.Hash, s []byte) bool { return string(h.Sum(nil)) == string(s) }

// ---- ortak denetim ----

func (c *Core) endTransferL(t *Transfer, state, why string) {
	if t.final() {
		return
	}
	t.State, t.Err = state, why
	t.gen++
	t.dropConn()
	closeSources(t.src)
	t.src = nil
	if t.prompt != nil {
		c.dropPromptL(t.prompt)
		t.prompt = nil
	}
	if state == "done" {
		t.base = t.Total
		t.cur.Store(0)
	}
	if state == "cancelled" && t.Dir == "in" {
		if d, err := c.partsDir(t.target); t.target != "" && err == nil {
			for _, f := range t.Files {
				os.Remove(filepath.Join(d, partName(t.Device, f)))
			}
		}
	}
	name := ""
	if p := c.d.Peers[t.Device]; p != nil {
		name = p.Name
	}
	path := t.lastPath
	if len(t.Files) > 1 {
		path = t.target
	}
	if t.Kind != "sync" || state == "failed" {
		c.d.History = append([]HistoryItem{{t.ID, t.Device, t.title(), name, t.Dir, state, why, len(t.Files), t.Total, time.Now().Unix(), path}}, c.d.History...)
		if len(c.d.History) > 200 {
			c.d.History = c.d.History[:200]
		}
	}
	c.emit(map[string]any{"type": "transfer.end", "id": t.ID, "device": t.Device, "peer": name, "name": t.title(), "dir": t.Dir, "kind": t.Kind, "state": state, "err": why, "count": len(t.Files), "path": path})
	c.save()
	c.touch()
	if t.Dir == "in" && (state == "done" || state == "failed") {
		if len(c.past) > 500 {
			c.past = map[string]string{}
		}
		c.past[t.Device+t.ID] = why
	}
	id := t.ID
	time.AfterFunc(4*time.Second, func() { // biten aktarım kısa süre görünür, sonra geçmişte kalır
		c.mu.Lock()
		delete(c.transfers, id)
		for i, x := range c.order {
			if x == id {
				c.order = append(c.order[:i:i], c.order[i+1:]...)
				break
			}
		}
		c.mu.Unlock()
		c.touch()
	})
}

func (c *Core) transferMsg(k *conn, m Msg) {
	var d struct{ Err string }
	if m.D != nil {
		json.Unmarshal(m.D, &d)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.transfers[m.I]
	if t == nil || t.Device != k.id || t.final() {
		return
	}
	switch m.T {
	case "offer.ok":
		if t.Dir == "out" && t.State == "offered" {
			t.State = "queued"
			c.scheduleL()
		}
	case "offer.no":
		if t.Dir == "out" {
			if e := cleanLabel(d.Err, 200); e != "" {
				c.endTransferL(t, "failed", e)
			} else {
				c.endTransferL(t, "rejected", "")
			}
			c.scheduleL()
		}
	case "t.pause":
		c.pauseL(t)
	case "t.resume":
		c.resumeL(t)
	case "t.cancel":
		c.endTransferL(t, "cancelled", "")
		c.scheduleL()
	case "t.fail":
		c.endTransferL(t, "failed", cleanLabel(d.Err, 200))
		c.scheduleL()
	}
}

func (c *Core) pauseL(t *Transfer) {
	if t.State == "active" || t.State == "queued" || t.State == "waiting" {
		t.State = "paused"
		t.gen++
		t.dropConn()
		t.cur.Store(0)
		c.scheduleL()
	}
}

func (c *Core) resumeL(t *Transfer) {
	if t.State == "paused" || t.State == "waiting" {
		t.State, t.fails = "queued", 0
		if t.Dir == "out" {
			c.scheduleL()
		}
		c.touch()
	}
}

func (c *Core) control(id, what string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.transfers[id]
	if t == nil || t.final() {
		return errors.New("aktarım artık yok")
	}
	c.sendTo2L(t.Device, Msg{T: "t." + what, I: id})
	switch what {
	case "pause":
		c.pauseL(t)
	case "resume":
		c.resumeL(t)
	case "cancel":
		c.endTransferL(t, "cancelled", "")
		c.scheduleL()
	}
	return nil
}

func (c *Core) connLost(dev string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, t := range c.transfers {
		if t.Device == dev && (t.State == "active" || t.State == "queued") {
			t.gen++
			t.dropConn()
			t.cur.Store(0)
			t.State = "waiting"
		}
	}
	c.touch()
}

func (c *Core) resumeTransfers(dev string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range c.order {
		t := c.transfers[id]
		if t == nil || t.Device != dev || t.Dir != "out" {
			continue
		}
		switch t.State {
		case "waiting":
			t.State = "queued"
		case "offered":
			c.sendTo2L(dev, newMsg("offer", t.ID, offer{t.Kind, t.Files}))
		}
	}
	c.scheduleL()
}
