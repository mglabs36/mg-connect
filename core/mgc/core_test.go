package mgc

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type node struct {
	*Core
	t   *testing.T
	dir string
	ev  chan map[string]any
}

func newNode(t *testing.T, name, os_ string, caps ...string) *node {
	t.Helper()
	return nodeAt(t, t.TempDir(), name, os_, caps...)
}

func nodeAt(t *testing.T, d, name, os_ string, caps ...string) *node {
	t.Helper()
	c, err := Start(Config{DataDir: d + "/data", DownloadDir: d + "/in", SyncDir: d + "/sync", Name: name, OS: os_, Port: -1, NoUDP: true, Loopback: true, Caps: caps})
	if err != nil {
		t.Fatal(err)
	}
	n := &node{c, t, d, make(chan map[string]any, 10000)}
	go func() {
		for c.ctx.Err() == nil {
			if s := c.NextEvent(time.Second); s != "" {
				var m map[string]any
				json.Unmarshal([]byte(s), &m)
				if m["type"] != "state" {
					n.ev <- m
				}
			}
		}
	}()
	t.Cleanup(c.Stop)
	return n
}

func (n *node) do(m map[string]any) (any, error) {
	b, _ := json.Marshal(m)
	return n.call(b)
}

func (n *node) must(m map[string]any) any {
	n.t.Helper()
	r, err := n.do(m)
	if err != nil {
		n.t.Fatalf("%v: %v", m["m"], err)
	}
	return r
}

func (n *node) wait(typ string) map[string]any {
	n.t.Helper()
	end := time.After(20 * time.Second)
	for {
		select {
		case e := <-n.ev:
			if e["type"] == typ {
				return e
			}
		case <-end:
			n.t.Fatalf("%s: %s olayı gelmedi", n.d.Settings.Name, typ)
		}
	}
}

func until(t *testing.T, what string, f func() bool) {
	t.Helper()
	for i := 0; i < 2000; i++ {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("olmadı: " + what)
}

func (n *node) prompt(kind string) Prompt {
	n.t.Helper()
	var p Prompt
	until(n.t, kind+" sorusu", func() bool {
		for _, x := range n.State().Prompts {
			if x.Kind == kind && !x.Waiting {
				p = x
				return true
			}
		}
		return false
	})
	return p
}

func (n *node) answer(p Prompt, ok bool, more ...string) {
	n.t.Helper()
	a := map[string]any{"id": p.ID, "ok": ok}
	if len(more) > 0 {
		a["policy"] = more[0]
	}
	n.must(map[string]any{"m": "prompt.answer", "answer": a})
}

func (n *node) dev(id string) DeviceView {
	for _, d := range n.State().Devices {
		if d.ID == id {
			return d
		}
	}
	return DeviceView{}
}

func pair(t *testing.T, a, b *node) {
	t.Helper()
	id := a.must(map[string]any{"m": "peer.add", "host": "127.0.0.1", "port": b.port}).(string)
	if id != b.ID() {
		t.Fatal("kimlik yanlış")
	}
	a.must(map[string]any{"m": "pair.start", "device": id})
	pa, pb := a.prompt("pair"), b.prompt("pair")
	if pa.Code != pb.Code || len(pa.Code) != 6 {
		t.Fatalf("kodlar farklı: %q %q", pa.Code, pb.Code)
	}
	a.answer(pa, true)
	time.Sleep(30 * time.Millisecond)
	if a.dev(b.ID()).Paired || b.dev(a.ID()).Paired {
		t.Fatal("iki onay olmadan eşleşti")
	}
	b.answer(pb, true)
	until(t, "eşleşme", func() bool {
		return a.dev(b.ID()).Paired && b.dev(a.ID()).Paired && a.dev(b.ID()).Granted[PermFiles] && b.dev(a.ID()).Granted[PermFiles]
	})
}

func (n *node) perm(dev string, p string, on bool) {
	n.t.Helper()
	n.must(map[string]any{"m": "device.perms", "device": dev, "perms": map[string]bool{p: on}})
}

func write(t *testing.T, p string, b []byte) string {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func random(n int) []byte { b := make([]byte, n); rand.Read(b); return b }

func (n *node) send(to string, paths ...string) string {
	n.t.Helper()
	var it []map[string]any
	for _, p := range paths {
		it = append(it, map[string]any{"path": p})
	}
	return n.must(map[string]any{"m": "send", "device": to, "items": it}).(string)
}

func TestPairAndPersist(t *testing.T) {
	a, b := newNode(t, "Telefon", "ios"), newNode(t, "Bilgisayar", "linux")
	pair(t, a, b)
	if p := b.dev(a.ID()).Perms; p[PermCommands] || p[PermPower] || p[PermScreen] || p[PermClipboard] || p[PermNotif] || p[PermSync] || p[PermPresenter] {
		t.Fatal("hassas izin varsayılan olarak açık")
	}
	id := b.ID()
	b.Stop()
	until(t, "kopma", func() bool { return !a.dev(id).Connected })
	// Yeniden açılınca kimlik korunur ve telefon kendiliğinden bağlanır
	b2 := nodeAt(t, b.dir, "", "linux")
	if b2.ID() != id || !b2.dev(a.ID()).Paired {
		t.Fatal("kayıt korunmadı")
	}
	a.must(map[string]any{"m": "peer.found", "id": id, "name": "Bilgisayar", "os": "linux", "host": "127.0.0.1", "port": b2.port})
	until(t, "yeniden bağlanma", func() bool { return a.dev(id).Connected && b2.dev(a.ID()).Connected })
	// Eşleştirmeyi kaldırmak iki tarafı da temizler
	a.must(map[string]any{"m": "device.unpair", "device": id})
	until(t, "ayrılma", func() bool { return !a.dev(id).Paired && !b2.dev(a.ID()).Paired })
}

func TestPairReject(t *testing.T) {
	a, b := newNode(t, "A", "android"), newNode(t, "B", "linux")
	a.must(map[string]any{"m": "peer.add", "host": "127.0.0.1", "port": b.port})
	a.must(map[string]any{"m": "pair.start", "device": b.ID()})
	a.answer(a.prompt("pair"), true)
	b.answer(b.prompt("pair"), false)
	a.wait("pair.failed")
	if a.dev(b.ID()).Paired || b.dev(a.ID()).Paired || len(a.State().Prompts) > 0 {
		t.Fatal("reddedilen cihaz eşleşti")
	}
	// Reddedilen cihaz hemen yeniden soramaz
	a.must(map[string]any{"m": "pair.start", "device": b.ID()})
	a.wait("pair.failed")
	if len(b.State().Prompts) > 0 {
		t.Fatal("art arda soru açıldı")
	}
}

func TestQRPair(t *testing.T) {
	a, b := newNode(t, "Telefon", "ios"), newNode(t, "Bilgisayar", "linux")
	r := b.must(map[string]any{"m": "pair.qr.show"}).(map[string]any)
	url := r["url"].(string)
	// Yanlış sır kabul edilmez
	bad := strings.Replace(url, "&s=", "&s=aa", 1)
	bad = bad[:strings.Index(bad, "&s=")+29] + url[strings.Index(url, "&p="):]
	if _, err := a.do(map[string]any{"m": "pair.qr.scan", "url": bad}); err != nil {
		t.Fatal(err)
	}
	a.wait("pair.failed")
	a.must(map[string]any{"m": "pair.qr.scan", "url": url})
	p := b.prompt("pair")
	if p.Code != "" || b.dev(a.ID()).Paired {
		t.Fatal("QR onaysız eşleşti")
	}
	b.answer(p, true)
	until(t, "QR eşleşme", func() bool { return a.dev(b.ID()).Paired && b.dev(a.ID()).Paired })
	c := newNode(t, "Yabancı", "android")
	c.do(map[string]any{"m": "pair.qr.scan", "url": url})
	c.wait("pair.failed")
	// Kimliği değiştirilmiş kod başka cihaza bağlanmaz
	b.must(map[string]any{"m": "pair.qr.show"})
	if _, err := c.do(map[string]any{"m": "pair.qr.scan", "url": strings.Replace(url, b.ID(), a.ID(), 1)}); err == nil {
		t.Fatal("yanlış kimlik kabul edildi")
	}
}

// Eşleşmemiş cihaz hiçbir özelliğe erişemez, paketleri el ile yazsa bile.
func TestUnpairedCannotAct(t *testing.T) {
	b := newNode(t, "Kurban", "linux")
	idn, _ := loadIdentity(t.TempDir())
	n, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", b.port))
	if err != nil {
		t.Fatal(err)
	}
	tc := tls.Client(n, idn.tlsConfig(""))
	writeFrame(tc, first{K: "ctl", Hello: &Hello{Name: "Saldırgan", Paired: true}})
	var h Hello
	if err := readFrame(tc, 1<<16, &h); err != nil || h.Paired {
		t.Fatal(err, h)
	}
	for _, m := range []Msg{newMsg("text", "", map[string]string{"text": "x"}), newMsg("clip", "", map[string]string{"text": "x"}),
		newMsg("offer", randID(), offer{"files", []FileItem{{"a", 1, 1}}}), newMsg("req", "1", request{M: "power.lock"}), newMsg("notif", "", Notif{Title: "x"}),
		newMsg("sync.index", "", syncIndex{Reply: true}), newMsg("sync.pull", "", []string{"a"}), {T: "unpair"}, {T: "pair.confirm"}, {T: "pair.reveal"}} {
		if err := writeFrame(tc, m); err != nil {
			t.Fatal(err)
		}
	}
	tc.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
	var r Msg
	if err := readFrame(tc, 1<<20, &r); err == nil {
		t.Fatalf("yanıt verdi: %+v", r)
	}
	s := b.State()
	if len(b.ev) != 0 || len(s.Prompts) != 0 || len(s.Transfers) != 0 || s.Devices[0].Paired {
		t.Fatal("eşleşmemiş cihaz etki yarattı")
	}
	// Veri bağlantısı da açamaz
	n2, _ := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", b.port))
	t2 := tls.Client(n2, idn.tlsConfig(""))
	writeFrame(t2, first{K: "data", Kind: "speed", ID: "1"})
	t2.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := t2.Read(make([]byte, 1)); err == nil || os.IsTimeout(err) {
		t.Fatal("veri bağlantısı açık kaldı", err)
	}
	// Aşırı büyük mesaj belleğe alınmaz
	n3, _ := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", b.port))
	t3 := tls.Client(n3, idn.tlsConfig(""))
	t3.Write([]byte{0x7f, 0, 0, 0})
	t3.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := t3.Read(make([]byte, 1)); err == nil || os.IsTimeout(err) {
		t.Fatal("büyük mesaj reddedilmedi", err)
	}
	// TLS 1.2 ve sertifikasız bağlantı reddedilir
	for _, cfg := range []*tls.Config{{InsecureSkipVerify: true, NextProtos: []string{alpn}}, {InsecureSkipVerify: true, MaxVersion: tls.VersionTLS12, Certificates: []tls.Certificate{idn.cert}}} {
		n4, _ := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", b.port))
		t4 := tls.Client(n4, cfg)
		t4.SetDeadline(time.Now().Add(2 * time.Second))
		if t4.Handshake() == nil {
			if _, err := t4.Read(make([]byte, 1)); err == nil || os.IsTimeout(err) {
				t.Fatal("zayıf bağlantı kabul edildi")
			}
		}
	}
}

// Araya giren biri iki tarafa farklı anahtar gösterirse kodlar tutmaz.
func TestMITMCodesDiffer(t *testing.T) {
	same := 0
	for i := 0; i < 200; i++ {
		nA, nB, nM := nonce(), nonce(), nonce()
		if sas("telefon", "saldirgan", nA, nM) == sas("saldirgan", "bilgisayar", nM, nB) {
			same++
		}
	}
	if same > 1 {
		t.Fatal("kodlar çakışıyor")
	}
}

func TestBadCommit(t *testing.T) {
	b := newNode(t, "B", "linux")
	idn, _ := loadIdentity(t.TempDir())
	n, _ := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", b.port))
	tc := tls.Client(n, idn.tlsConfig(""))
	writeFrame(tc, first{K: "ctl", Hello: &Hello{Name: "S"}})
	var h Hello
	readFrame(tc, 1<<16, &h)
	writeFrame(tc, newMsg("pair.req", "", pairData{Commit: digest("mgc-commit1", nonce(), []byte(idn.id), []byte(b.ID()))}))
	var m Msg
	readFrame(tc, 1<<16, &m)
	writeFrame(tc, newMsg("pair.reveal", "", pairData{Nonce: nonce()}))
	readFrame(tc, 1<<16, &m)
	if m.T != "pair.cancel" || len(b.State().Prompts) != 0 {
		t.Fatal("bozuk taahhüt kabul edildi", m.T)
	}
}

func TestTransfer(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	src := t.TempDir()
	big := random(20<<20 + 7)
	write(t, src+"/Fotoğraf 📷.jpg", big)
	write(t, src+"/klasör/alt/boş.txt", nil)
	for i := 0; i < 300; i++ {
		write(t, fmt.Sprintf("%s/klasör/%d.bin", src, i), random(i*13))
	}
	// İki yönde de: bağlantıyı açan ve açmayan taraf gönderir
	for _, p := range []struct{ from, to *node }{{a, b}, {b, a}} {
		id := p.from.send(p.to.ID(), src+"/Fotoğraf 📷.jpg", src+"/klasör")
		q := p.to.prompt("files")
		if q.Count != 302 || len(q.Conflicts) != 0 {
			t.Fatalf("%+v", q)
		}
		if _, err := os.Stat(p.to.dir + "/in/klasör"); err == nil {
			t.Fatal("onaydan önce yazıldı")
		}
		p.to.answer(q, true)
		if e := p.from.wait("transfer.end"); e["state"] != "done" || e["id"] != id {
			t.Fatal(e)
		}
		p.to.wait("transfer.end")
		got, _ := os.ReadFile(p.to.dir + "/in/Fotoğraf 📷.jpg")
		x, _ := os.ReadFile(p.to.dir + "/in/klasör/299.bin")
		y, _ := os.ReadFile(src + "/klasör/299.bin")
		if !bytes.Equal(got, big) || !bytes.Equal(x, y) {
			t.Fatal("içerik farklı")
		}
		if _, err := os.Stat(p.to.dir + "/in/klasör/alt/boş.txt"); err != nil {
			t.Fatal(err)
		}
	}
	if h := b.State().History; len(h) != 2 || h[0].State != "done" {
		t.Fatal(h)
	}
}

func TestConflictPolicies(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	f := write(t, t.TempDir()+"/not.txt", []byte("yeni"))
	for _, c := range []struct{ policy, want, extra string }{{"rename", "eski", "yeni"}, {"overwrite", "yeni", ""}, {"skip", "eski", ""}} {
		os.RemoveAll(b.dir + "/in")
		write(t, b.dir+"/in/not.txt", []byte("eski"))
		a.send(b.ID(), f)
		q := b.prompt("files")
		if len(q.Conflicts) != 1 {
			t.Fatal("çakışma bildirilmedi")
		}
		b.answer(q, true, c.policy)
		b.wait("transfer.end")
		x, _ := os.ReadFile(b.dir + "/in/not.txt")
		y, _ := os.ReadFile(b.dir + "/in/not (1).txt")
		if string(x) != c.want || string(y) != c.extra {
			t.Fatalf("%s: %q %q", c.policy, x, y)
		}
	}
}

// Bağlantı aktarımın ortasında birkaç kez kopar, dosya yine eksiksiz gelir.
func TestResumeAfterDrop(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	data := random(300 << 20)
	f := write(t, t.TempDir()+"/film.mkv", data)
	id := a.send(b.ID(), f)
	b.answer(b.prompt("files"), true)
	resumed := false
	t0 := time.Now()
	for i := 0; i < 3; i++ {
		var at int64
		until(t, "ilerleme", func() bool {
			b.mu.Lock()
			defer b.mu.Unlock()
			tr := b.transfers[id]
			if tr == nil || tr.State == "done" {
				return true
			}
			at = tr.cur.Load()
			return tr.State == "active" && at > int64(i*60+20)<<20
		})
		resumed = resumed || at > 0
		t.Logf("%d. kopma: %.2f sn, %d MB", i+1, time.Since(t0).Seconds(), at>>20)
		b.mu.Lock()
		if k := b.conns[a.ID()]; k != nil {
			if i == 1 {
				k.close() // denetim bağlantısı da kopar
			}
		}
		if tr := b.transfers[id]; tr != nil && tr.net != nil {
			tr.net.Close()
		}
		b.mu.Unlock()
	}
	if e := b.wait("transfer.end"); e["state"] != "done" {
		t.Fatal(e)
	}
	got, _ := os.ReadFile(b.dir + "/in/film.mkv")
	if !resumed || !bytes.Equal(got, data) {
		t.Fatal("dosya farklı")
	}
	if es, _ := os.ReadDir(b.dir + "/in/" + partsName); len(es) != 0 {
		t.Fatal("yarım dosya kaldı")
	}
}

// Alıcı uygulama yeniden başlasa da aynı dosya kaldığı yerden sürer.
func TestResumeAfterRestart(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	data := random(200 << 20)
	f := write(t, t.TempDir()+"/yedek.tar", data)
	id := a.send(b.ID(), f)
	b.answer(b.prompt("files"), true)
	until(t, "ilerleme", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.transfers[id].cur.Load() > 20<<20
	})
	b.Stop()
	es, _ := os.ReadDir(b.dir + "/in/" + partsName)
	if len(es) != 1 {
		t.Fatal("yarım dosya saklanmadı")
	}
	st, _ := es[0].Info()
	b2 := nodeAt(t, b.dir, "", "linux")
	a.must(map[string]any{"m": "peer.found", "id": b2.ID(), "name": "B", "os": "linux", "host": "127.0.0.1", "port": b2.port})
	b2.answer(b2.prompt("files"), true)
	until(t, "kaldığı yer", func() bool {
		b2.mu.Lock()
		defer b2.mu.Unlock()
		tr := b2.transfers[id]
		return tr == nil || tr.done() >= st.Size()
	})
	if e := b2.wait("transfer.end"); e["state"] != "done" {
		t.Fatal(e)
	}
	if got, _ := os.ReadFile(b.dir + "/in/yedek.tar"); !bytes.Equal(got, data) {
		t.Fatal("dosya farklı")
	}
}

func TestPauseCancelReject(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	f := write(t, t.TempDir()+"/x.bin", random(200<<20))
	for _, who := range []*node{a, b} {
		id := a.send(b.ID(), f)
		b.answer(b.prompt("files"), true)
		until(t, "başlama", func() bool { s := b.State().Transfers; return len(s) > 0 && s[len(s)-1].Done > 5<<20 })
		who.must(map[string]any{"m": "transfer.pause", "id": id})
		until(t, "duraklama", func() bool {
			for _, n := range []*node{a, b} {
				for _, x := range n.State().Transfers {
					if x.ID == id && x.State != "paused" {
						return false
					}
				}
			}
			return true
		})
		who.must(map[string]any{"m": "transfer.resume", "id": id})
		if e := b.wait("transfer.end"); e["state"] != "done" {
			t.Fatal(e)
		}
		a.wait("transfer.end")
	}
	id := a.send(b.ID(), f)
	b.answer(b.prompt("files"), true)
	until(t, "başlama", func() bool { s := b.State().Transfers; return len(s) > 0 && s[len(s)-1].Done > 5<<20 })
	b.must(map[string]any{"m": "transfer.cancel", "id": id})
	if e := a.wait("transfer.end"); e["state"] != "cancelled" {
		t.Fatal(e)
	}
	if es, _ := os.ReadDir(b.dir + "/in/" + partsName); len(es) != 0 {
		t.Fatal("iptalden sonra yarım dosya kaldı")
	}
	a.send(b.ID(), f)
	b.answer(b.prompt("files"), false)
	if e := a.wait("transfer.end"); e["state"] != "rejected" {
		t.Fatal(e)
	}
}

func TestCorruptPartIsRefetched(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	data := random(3 << 20)
	f := write(t, t.TempDir()+"/x.bin", data)
	st, _ := os.Stat(f)
	// Önceden kalmış ama bozulmuş yarım dosya
	write(t, b.dir+"/in/"+partsName+"/"+partName(a.ID(), FileItem{"x.bin", st.Size(), st.ModTime().UnixMilli()}), random(1<<20))
	a.send(b.ID(), f)
	b.answer(b.prompt("files"), true)
	if e := b.wait("transfer.end"); e["state"] != "done" {
		t.Fatal(e)
	}
	if got, _ := os.ReadFile(b.dir + "/in/x.bin"); !bytes.Equal(got, data) {
		t.Fatal("bozuk dosya kabul edildi")
	}
}

func TestSafeRel(t *testing.T) {
	for _, p := range []string{"", "/etc/passwd", "../x", "a/../../x", "a//b", "a/./b", "a\x00b", partsName + "/x", strings.Repeat("a/", 50) + "b"} {
		if r, err := safeRel(p); err == nil {
			t.Errorf("%q geçti: %q", p, r)
		}
	}
	for in, want := range map[string]string{"a/b.txt": "a/b.txt", `..\..\x`: ".._.._x", "C:\\x": "C__x", "ad. ": "ad", "şarkı🎵.mp3": "şarkı🎵.mp3"} {
		if r, err := safeRel(in); err != nil || r != want {
			t.Errorf("%q -> %q %v", in, r, err)
		}
	}
	// Hedef klasördeki sembolik bağ dışarı yazdırmaz
	d, out := t.TempDir(), t.TempDir()
	os.Symlink(out, d+"/bag")
	if _, err := target(d, "bag/x", true); err == nil {
		t.Error("sembolik bağ izlendi")
	}
}

func TestMaliciousOffer(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	for _, p := range []string{"../../kotu", "/etc/x"} {
		a.sendTo(b.ID(), newMsg("offer", randID(), offer{"files", []FileItem{{p, 1, 1}}}))
	}
	a.sendTo(b.ID(), newMsg("offer", randID(), offer{"sync", []FileItem{{"x", 1, 1}}}))
	a.sendTo(b.ID(), newMsg("offer", randID(), offer{"files", []FileItem{{"x", -5, 1}}}))
	time.Sleep(200 * time.Millisecond)
	if s := b.State(); len(s.Prompts)+len(s.Transfers) != 0 {
		t.Fatal("kötü teklif kabul edildi")
	}
}

func TestRulesAndPermission(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	jpg, exe := write(t, t.TempDir()+"/a.JPG", random(1000)), write(t, t.TempDir()+"/a.sh", random(1000))
	b.must(map[string]any{"m": "device.rules", "device": a.ID(), "rules": Rules{Auto: true, MaxMB: 1, Exts: []string{".jpg"}}})
	a.send(b.ID(), jpg)
	if e := b.wait("transfer.end"); e["state"] != "done" {
		t.Fatal(e)
	}
	a.send(b.ID(), exe)
	b.answer(b.prompt("files"), false)
	b.perm(a.ID(), PermFiles, false)
	a.wait("transfer.end")
	a.wait("transfer.end")
	a.send(b.ID(), jpg)
	if e := a.wait("transfer.end"); e["state"] != "failed" {
		t.Fatal(e)
	}
}

func TestClipboardNoLoop(t *testing.T) {
	a, b := newNode(t, "A", "android"), newNode(t, "B", "linux")
	pair(t, a, b)
	a.must(map[string]any{"m": "clip.local", "text": "kapalıyken"})
	a.perm(b.ID(), PermClipboard, true)
	a.must(map[string]any{"m": "clip.local", "text": "tek taraf açık"})
	time.Sleep(100 * time.Millisecond)
	b.perm(a.ID(), PermClipboard, true)
	a.must(map[string]any{"m": "clip.local", "text": "merhaba"})
	if e := b.wait("clip"); e["text"] != "merhaba" {
		t.Fatal(e)
	}
	// Platform panoya yazınca değişiklik haberi geri gelir, bu geri gönderilmemeli
	b.must(map[string]any{"m": "clip.local", "text": "merhaba"})
	time.Sleep(150 * time.Millisecond)
	for len(a.ev) > 0 {
		if e := <-a.ev; e["type"] == "clip" {
			t.Fatal("döngü")
		}
	}
	b.must(map[string]any{"m": "clip.local", "text": "cevap"})
	if e := a.wait("clip"); e["text"] != "cevap" {
		t.Fatal(e)
	}
}

func TestRemoteAndCommands(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	remote := func(m string, p any) (any, error) {
		return a.do(map[string]any{"m": "remote", "device": b.ID(), "method": m, "params": p})
	}
	for _, m := range []string{"power.lock", "commands.list", "commands.run", "screen.get", "presenter.key", "command.exec", "yok"} {
		if _, err := remote(m, nil); err == nil {
			t.Fatal(m + " izinsiz çalıştı")
		}
	}
	b.must(map[string]any{"m": "settings", "set": map[string]any{"commands": []Command{{ID: "k1", Name: "Yedekle", Cmd: "gizli-komut", Confirm: true}, {ID: "k2", Name: "Selam", Cmd: "echo selam"}}}})
	b.perm(a.ID(), PermCommands, true)
	l, err := remote("commands.list", nil)
	if s, _ := json.Marshal(l); err != nil || strings.Contains(string(s), "gizli") || !strings.Contains(string(s), "Yedekle") {
		t.Fatal(string(s), err)
	}
	exec := func() {
		e := b.wait("host")
		for e["method"] != "command.exec" {
			e = b.wait("host")
		}
		p := e["params"].(map[string]any)
		b.must(map[string]any{"m": "host.reply", "id": e["req"], "result": map[string]any{"out": p["cmd"]}})
	}
	go exec()
	if r, err := remote("commands.run", map[string]string{"id": "k2"}); err != nil || !strings.Contains(string(r.(json.RawMessage)), "echo selam") {
		t.Fatal(r, err)
	}
	go func() { b.answer(b.prompt("command"), false) }()
	if _, err := remote("commands.run", map[string]string{"id": "k1"}); err == nil {
		t.Fatal("reddedilen komut çalıştı")
	}
	go func() { b.answer(b.prompt("command"), true); exec() }()
	if _, err := remote("commands.run", map[string]string{"id": "k1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := remote("commands.run", map[string]string{"id": "rm -rf /"}); err == nil {
		t.Fatal("tanımsız komut çalıştı")
	}
}

func TestNotifications(t *testing.T) {
	a, b := newNode(t, "A", "android"), newNode(t, "B", "linux")
	pair(t, a, b)
	post := func(pkg, title string) {
		a.must(map[string]any{"m": "notif", "notif": Notif{Key: "1", Pkg: pkg, App: pkg, Title: title}})
	}
	post("app.bir", "gitmemeli")
	a.perm(b.ID(), PermNotif, true)
	b.perm(a.ID(), PermNotif, true)
	a.must(map[string]any{"m": "settings", "set": map[string]any{"notifApps": map[string]any{"app.bir": NotifApp{"Bir", false}}}})
	post("app.bir", "engelli")
	post("app.iki", "gelmeli")
	if e := b.wait("notif"); e["title"] != "gelmeli" {
		t.Fatal(e)
	}
}

func TestSpeedAndStream(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux", "camera.view")
	pair(t, a, b)
	r := a.must(map[string]any{"m": "speed", "device": b.ID()}).(speedRes)
	if r.Up < 1e6 || r.Down < 1e6 || r.RTT <= 0 {
		t.Fatalf("%+v", r)
	}
	t.Logf("hız: %.0f / %.0f MB/s, %.2f ms", r.Up/1e6, r.Down/1e6, r.RTT)
	id := a.must(map[string]any{"m": "stream.open", "device": b.ID()}).(string)
	b.wait("camera.start")
	f := random(700 << 10)
	a.SendFrame(id, f)
	b.wait("camera.frame")
	if !bytes.Equal(b.TakeFrame(id), f) || b.TakeFrame(id) != nil {
		t.Fatal("kare farklı")
	}
	b.must(map[string]any{"m": "stream.close", "id": id})
	a.wait("camera.end")
	b.perm(a.ID(), PermCamera, false)
	until(t, "izin haberi", func() bool { return !a.dev(b.ID()).Granted[PermCamera] })
	if _, err := a.do(map[string]any{"m": "stream.open", "device": b.ID()}); err == nil {
		t.Fatal("izinsiz akış açıldı")
	}
}

func TestSync(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	A, B := a.dir+"/sync/", b.dir+"/sync/"
	rd := func(p string) string { x, _ := os.ReadFile(p); return string(x) }
	write(t, A+"not.txt", []byte("bir"))
	write(t, B+"alt/resim.png", []byte("resim"))
	write(t, A+"ortak.txt", []byte("aynı"))
	write(t, B+"ortak.txt", []byte("aynı"))
	if err := a.syncNow(b.ID(), true, true); err == nil {
		t.Fatal("izinsiz eşitleme")
	}
	b.perm(a.ID(), PermSync, true)
	a.perm(b.ID(), PermSync, true)
	until(t, "ilk eşitleme", func() bool { return rd(B+"not.txt") == "bir" && rd(A+"alt/resim.png") == "resim" })
	idle := func() {
		until(t, "sakinleşme", func() bool {
			for _, x := range []struct{ n, m *node }{{a, b}, {b, a}} {
				if v := x.n.dev(x.m.ID()).Sync; v == nil || v.Pending > 0 || v.Busy {
					return false
				}
			}
			return true
		})
	}
	idle()
	sync := func() { a.must(map[string]any{"m": "sync.now", "device": b.ID()}) }
	// Tek tarafta değişiklik
	write(t, B+"not.txt", []byte("iki, daha uzun"))
	sync()
	until(t, "güncelleme", func() bool { return rd(A+"not.txt") == "iki, daha uzun" })
	idle()
	// Silinen dosya diğer tarafı silmez, geri de gelmez
	os.Remove(A + "alt/resim.png")
	sync()
	time.Sleep(500 * time.Millisecond)
	if rd(B+"alt/resim.png") != "resim" || rd(A+"alt/resim.png") != "" {
		t.Fatal("silme davranışı yanlış")
	}
	// İki tarafta birden değişiklik: hiçbir içerik kaybolmaz
	write(t, A+"not.txt", []byte("A değiştirdi"))
	time.Sleep(20 * time.Millisecond)
	write(t, B+"not.txt", []byte("B daha sonra değiştirdi"))
	sync()
	until(t, "çakışma", func() bool { return rd(A+"not.txt") == "B daha sonra değiştirdi" })
	m, _ := filepath.Glob(A + "not (çakışma*")
	if len(m) != 1 || rd(m[0]) != "A değiştirdi" {
		t.Fatal("çakışma kopyası yok", m, rd(m[0]), "/", rd(m[len(m)-1]))
	}
}

// Klasör değişince eldeki dosyalar silinmiş sayılmaz, yeni klasöre yeniden iner
func TestSyncMoved(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "android")
	pair(t, a, b)
	write(t, a.dir+"/sync/not.txt", []byte("bir"))
	b.perm(a.ID(), PermSync, true)
	a.perm(b.ID(), PermSync, true)
	until(t, "ilk eşitleme", func() bool { x, _ := os.ReadFile(b.dir + "/sync/not.txt"); return string(x) == "bir" })
	b.must(map[string]any{"m": "settings", "set": map[string]any{"syncDir": b.dir + "/yeni/Eşitleme"}})
	until(t, "yeni klasör", func() bool { x, _ := os.ReadFile(b.dir + "/yeni/Eşitleme/not.txt"); return string(x) == "bir" })
}

// İstenip gelmeyen dosya yeniden istenir
func TestSyncStuck(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "android")
	pair(t, a, b)
	b.perm(a.ID(), PermSync, true)
	a.perm(b.ID(), PermSync, true)
	until(t, "bağlantı", func() bool { return b.dev(a.ID()).Sync != nil && b.dev(a.ID()).Sync.Last > 0 })
	h := fmt.Sprintf("%x", sha256.Sum256([]byte("bir")))
	b.mu.Lock()
	s := b.syncStateL(a.ID())
	s.pending["not.txt"], s.asked = h, time.Now().Add(-time.Minute)
	b.mu.Unlock()
	write(t, a.dir+"/sync/not.txt", []byte("bir"))
	b.syncScan()
	until(t, "yeniden isteme", func() bool { x, _ := os.ReadFile(b.dir + "/sync/not.txt"); return string(x) == "bir" })
}

// Uygulama arkadayken seyrek yoklanan bağlantı kopmaz, öne gelince hemen canlanır, dosya da gider
func TestQuiet(t *testing.T) {
	e, q := pingEvery, pingQuiet
	pingEvery, pingQuiet = 200*time.Millisecond, 700*time.Millisecond
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "android")
	t.Cleanup(func() { a.Stop(); b.Stop(); pingEvery, pingQuiet = e, q })
	pair(t, a, b)
	a.mu.Lock()
	k := a.conns[b.ID()]
	a.mu.Unlock()
	for i := 0; i < 12; i++ {
		a.must(map[string]any{"m": "ui", "on": i%3 == 0})
		b.must(map[string]any{"m": "ui", "on": i%4 == 0})
		time.Sleep(time.Duration(100+i*130) * time.Millisecond)
		if i%5 == 4 {
			a.sendTo(b.ID(), Msg{T: "bos"})
		}
	}
	write(t, a.dir+"/x.bin", random(3<<20))
	a.send(b.ID(), a.dir+"/x.bin")
	b.answer(b.prompt("files"), true)
	until(t, "arkada aktarım", func() bool { _, err := os.Stat(b.dir + "/in/x.bin"); return err == nil })
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.conns[b.ID()] != k {
		t.Fatal("bağlantı koptu")
	}
}

func TestSimultaneousDial(t *testing.T) {
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	for i := 0; i < 5; i++ {
		a.mu.Lock()
		k := a.conns[b.ID()]
		a.mu.Unlock()
		if k != nil {
			k.close()
		}
		until(t, "kopma", func() bool { return !a.dev(b.ID()).Connected && !b.dev(a.ID()).Connected || i > 0 })
		go a.dial(fmt.Sprintf("127.0.0.1:%d", b.port), b.ID())
		go b.dial(fmt.Sprintf("127.0.0.1:%d", a.port), a.ID())
		until(t, "bağlanma", func() bool { return a.dev(b.ID()).Connected && b.dev(a.ID()).Connected })
	}
	time.Sleep(1500 * time.Millisecond)
	if !a.dev(b.ID()).Connected || !b.dev(a.ID()).Connected {
		t.Fatal("bağlantı oturmadı")
	}
	if _, err := a.ping(b.ID()); err != nil {
		t.Fatal(err)
	}
}

func TestWakeKeepsListening(t *testing.T) {
	a, b := newNode(t, "A", "linux"), newNode(t, "B", "ios")
	pair(t, a, b)
	for i := 0; i < 3; i++ {
		b.must(map[string]any{"m": "wake"})
	}
	time.Sleep(700 * time.Millisecond)
	c := newNode(t, "C", "android")
	pair(t, c, b)
	b.ln.Close() // sistem dinleyiciyi kendisi kapatırsa da toparlanır
	time.Sleep(time.Second)
	d := newNode(t, "D", "android")
	pair(t, d, b)
}

func TestDiscoveryUDP(t *testing.T) {
	mk := func(name string) *node {
		d := t.TempDir()
		c, err := Start(Config{DataDir: d + "/d", DownloadDir: d + "/in", Name: name, OS: "linux", Port: -1, Loopback: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(c.Stop)
		return &node{c, t, d, nil}
	}
	a, b := mk("A"), mk("B")
	if a.udp == nil || b.udp == nil {
		t.Skip("UDP kapısı yok")
	}
	a.sendBeacon(b.udp.LocalAddr().(*net.UDPAddr), true)
	until(t, "karşılıklı bulma", func() bool { return b.dev(a.ID()).Name == "A" && a.dev(b.ID()).Name == "B" })
	if b.dev(a.ID()).Connected {
		t.Fatal("eşleşmeden bağlandı")
	}
	for _, s := range []string{"", "{", `{"mgc":1,"id":"kısa","port":1}`, `{"mgc":1,"id":"` + a.ID() + `","port":99999}`} {
		a.udp.WriteToUDP([]byte(s), b.udp.LocalAddr().(*net.UDPAddr))
	}
}

func FuzzOfferPath(f *testing.F) {
	f.Add("a/b")
	f.Add("../x")
	f.Fuzz(func(t *testing.T, p string) {
		r, err := safeRel(p)
		if err != nil {
			return
		}
		full := filepath.Join("/kok", filepath.FromSlash(r))
		if !strings.HasPrefix(full, "/kok/") || filepath.IsAbs(r) {
			t.Fatalf("%q -> %q", p, r)
		}
	})
}

func TestLargeFile(t *testing.T) {
	if os.Getenv("MGC_BIG") == "" {
		t.Skip("MGC_BIG ile çalışır")
	}
	a, b := newNode(t, "A", "ios"), newNode(t, "B", "linux")
	pair(t, a, b)
	p := t.TempDir() + "/5gb.bin"
	f, _ := os.Create(p)
	f.Truncate(5 << 30) // 4 GB sınırını aşan dosya
	f.WriteAt(random(1000), 5<<30-1000)
	f.Close()
	t0 := time.Now()
	a.send(b.ID(), p)
	b.answer(b.prompt("files"), true)
	until := time.After(5 * time.Minute)
	for {
		select {
		case e := <-b.ev:
			if e["type"] == "transfer.end" {
				if e["state"] != "done" {
					t.Fatal(e)
				}
				t.Logf("5 GB: %.1f sn, %.0f MB/s", time.Since(t0).Seconds(), 5*1024/time.Since(t0).Seconds())
				x, _ := fileHash(p)
				y, _ := fileHash(b.dir + "/in/5gb.bin")
				if x != y {
					t.Fatal("özet farklı")
				}
				return
			}
		case <-until:
			t.Fatal("bitmedi")
		}
	}
}
