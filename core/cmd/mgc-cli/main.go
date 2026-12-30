// mgc-cli, arayüzsüz bir MG Connect cihazıdır. Geliştirme ve platformlar arası testler içindir.
// Standart girdiden satır satır çekirdek çağrısı (JSON) okur, olayları ve yanıtları standart çıktıya yazar.
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mglabs36/mg-connect/core/mgc"
)

func main() {
	dir := flag.String("dir", filepath.Join(os.TempDir(), "mgc-cli"), "veri klasörü")
	name := flag.String("name", "Deneme cihazı", "cihaz adı")
	osName := flag.String("os", "linux", "bildirilecek işletim sistemi")
	port := flag.Int("port", 0, "kapı")
	yes := flag.Bool("yes", false, "bütün soruları kendiliğinden onayla (yalnızca test)")
	flag.Parse()
	c, err := mgc.Start(mgc.Config{DataDir: *dir + "/data", DownloadDir: *dir + "/in", SyncDir: *dir + "/sync", Name: *name, OS: *osName, Model: "mgc-cli", Port: *port,
		Caps: []string{"info", "files", "text", "clipboard", "notif.show", "media", "volume", "commands", "power", "screen", "presenter", "camera.view", "sync"}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var mu sync.Mutex
	out := func(s string) { mu.Lock(); fmt.Println(s); mu.Unlock() }
	b, _ := json.Marshal(map[string]any{"type": "ready", "id": c.ID(), "port": c.Port()})
	out(string(b))
	go func() {
		for {
			s := c.NextEvent(time.Second)
			if s == "" {
				continue
			}
			out(s)
			var e struct {
				Type, Req, Method string
				Prompt            struct{ ID string }
			}
			json.Unmarshal([]byte(s), &e)
			if e.Type == "prompt" && *yes {
				go func() {
					time.Sleep(1500 * time.Millisecond)
					a, _ := json.Marshal(map[string]any{"m": "prompt.answer", "answer": map[string]any{"id": e.Prompt.ID, "ok": true}})
					c.Call(string(a))
				}()
			}
			if e.Type == "host" {
				r, ok := answers[e.Method]
				q := map[string]any{"m": "host.reply", "id": e.Req}
				if ok {
					q["result"] = json.RawMessage(r)
				} else {
					q["result"] = map[string]any{}
				}
				a, _ := json.Marshal(q)
				c.Call(string(a))
			}
		}
	}()
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 32<<20)
	for in.Scan() {
		out(c.Call(in.Text()))
	}
	if *yes {
		select {} // girdi bitse de test cihazı açık kalsın
	}
	c.Stop()
}

// Ekran görüntüsü için test betikleri MGC_SCREEN ile bir JPEG verebilir
func screen() string {
	if b, err := os.ReadFile(os.Getenv("MGC_SCREEN")); err == nil {
		return base64.StdEncoding.EncodeToString(b)
	}
	return ""
}

var answers = map[string]string{
	"info.get":   `{"battery":78,"charging":true,"free":412316860416,"total":1000204886016,"system":"Fedora Linux 45 (KDE Plasma)"}`,
	"media.get":  `{"players":[{"id":"deneme","name":"Müzik Çalar","title":"Deneme Parçası","artist":"MG Connect","playing":true}]}`,
	"volume.get": `{"level":0.62,"muted":false}`,
	"screen.get": `{"jpeg":"` + screen() + `"}`,
}
