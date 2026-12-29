package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/skip2/go-qrcode"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"sync"
	"time"
)

//go:embed LICENSES.txt
var licenses []byte

//go:embed PocketOBS.lua
var lua []byte

//go:embed zxing.js
var zxing []byte

//go:embed jsQR.js
var decoder []byte

//go:embed localize.js
var localize []byte

//go:embed ui.html
var page []byte

type Config struct {
	StreamNote                                                  string
	Manual                                                      bool
	Password, Game, Discord, Mic, TID, DID, TToken, DToken, Key string
	Port                                                        int
}

var cfg = Config{Port: 4455}
var mu sync.Mutex
var state = M{}
var folder string
var ips []string

func key() string            { return fmt.Sprintf("%x", randBytes(8)) }
func randBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func set(k string, v any)    { mu.Lock(); state[k] = v; mu.Unlock() }
func config() Config         { mu.Lock(); defer mu.Unlock(); return cfg }
func file(s string) string   { return filepath.Join(folder, s) }
func save(name string, v any) error {
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	b, e := protect(data, true)
	if e != nil {
		return e
	}
	if e = os.WriteFile(file(name+".tmp"), b, 0600); e != nil {
		return e
	}
	return os.Rename(file(name+".tmp"), file(name))
}
func load(name string, v any) error {
	b, e := os.ReadFile(file(name))
	if e != nil {
		return e
	}
	b, e = protect(b, false)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

const pc = "localhost:17891"

func handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	addr, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(addr)
	admin := r.Host == pc && ip.IsLoopback() && r.Context().Value(http.LocalAddrContextKey).(net.Addr).(*net.TCPAddr).Port == 17891
	ok := false
	for _, a := range ips {
		if r.Host == a && (ip.IsPrivate() || ip.IsLoopback()) {
			ok = true
		}
	}
	deny := func() { http.Error(w, "Нет доступа", 403) }
	if !admin && !ok {
		deny()
		return
	}
	p := r.URL.Path
	if p == "/localize.js" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(localize)
		return
	}
	if (p == "/jsQR.js" || p == "/zxing.js") && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		if p == "/zxing.js" {
			w.Write(zxing)
		} else {
			w.Write(decoder)
		}
		return
	}
	if admin && p == "/licenses" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(licenses)
		return
	}
	if p == "/" || p == "/chat" || admin && p == "/auth" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	c := config()
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("X-Panel") == "" || (!admin && r.Header.Get("X-Panel") != c.Key) {
		deny()
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	out := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	switch p {
	case "/title":
		var q struct{ Edit *TitleEdit }
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			deny()
			return
		}
		out(twitchTitle(r.Context(), c, q.Edit))
	case "/note":
		var q struct {
			Value    *string
			Previous string
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			deny()
			return
		}
		if q.Value == nil {
			out(M{"value": c.StreamNote})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if cfg.StreamNote != q.Previous {
			out(M{"error": "Заметка изменена на другом устройстве. Скопируй текст и открой настройки эфира заново."})
			return
		}
		if len([]rune(*q.Value)) > 2000 {
			out(M{"error": "Максимум 2000 символов"})
			return
		}
		next := cfg
		next.StreamNote = *q.Value
		if save("settings.dat", next) != nil {
			out(M{"error": "Не удалось записать заметку"})
			return
		}
		cfg = next
		out(M{"value": next.StreamNote})
	case "/state":
		mu.Lock()
		b, _ := json.Marshal(state)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	case "/frame":
		mu.Lock()
		until = time.Now().Add(time.Second)
		s := frame
		mu.Unlock()
		out(s)
	case "/action":
		var j Job
		if json.NewDecoder(r.Body).Decode(&j) != nil {
			deny()
			return
		}
		if j.Op == "setupReplay" && !admin {
			deny()
			return
		}
		j.Reply = make(chan string, 1)
		select {
		case jobs <- j:
			select {
			case e := <-j.Reply:
				out(e)
			case <-time.After(6 * time.Second):
				out("Нет ответа OBS")
			}
		case <-time.After(2 * time.Second):
			out("OBS не отвечает")
		}
	default:
		if !admin {
			deny()
			return
		}
		switch p {
		case "/enable":
			out(enableOBS())
		case "/publish":
			var d Distribution
			if json.NewDecoder(r.Body).Decode(&d) != nil {
				deny()
				return
			}
			b, e := packaged(d)
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment; filename=PocketOBS_Setup.exe")
			w.Write(b)
		case "/settings":
			out(M{"published": published, "manual": c.Manual, "autoPort": localOBS().Port, "Port": c.Port, "Mic": c.Mic, "Game": c.Game, "Discord": c.Discord, "TID": c.TID, "DID": c.DID, "Key": c.Key, "ips": ips, "saved": c.Password != ""})
		case "/qr":
			for _, a := range ips {
				if r.URL.Query().Get("ip") == a {
					b, _ := qrcode.Encode("http://"+a+"/#"+c.Key, qrcode.High, 492)
					w.Header().Set("Content-Type", "image/png")
					w.Write(b)
					return
				}
			}
			deny()
		case "/save":
			var x struct {
				Config
				Reset, Logout bool
			}
			if json.NewDecoder(r.Body).Decode(&x) != nil {
				deny()
				return
			}
			mu.Lock()
			defer mu.Unlock()
			n := cfg
			if x.Reset {
				n.Key = key()
			} else if x.Logout {
				n.TToken = ""
				n.DToken = ""
			} else if x.TToken != "" {
				n.TToken = x.TToken
			} else if x.DToken != "" {
				n.DToken = x.DToken
			} else {
				if x.Port < 1 || x.Port > 65535 {
					out("Проверь порт")
					return
				}
				if published {
					x.TID = release.Twitch
					x.DID = release.Alerts
				}
				n.Manual = x.Manual
				if x.TID != n.TID {
					n.TToken = ""
				}
				if x.DID != n.DID {
					n.DToken = ""
				}
				n.Port = x.Port
				if !x.distinct() {
					out("Выбери разные источники для каждого канала")
					return
				}
				n.Game, n.Discord = x.Game, x.Discord
				n.Mic = x.Mic
				n.TID = x.TID
				n.DID = x.DID
				if x.Password != "" {
					n.Password = x.Password
				}
			}
			if save("settings.dat", n) != nil {
				out("Не удалось сохранить")
				return
			}
			cfg = n
			out("")
		case "/quit":
			out("")
			go func() { time.Sleep(time.Second); os.Exit(0) }()
		default:
			deny()
		}
	}
}
func server(l net.Listener) {
	s := http.Server{Handler: http.HandlerFunc(handle), ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	s.Serve(l)
}
func main() {
	if !install() {
		return
	}
	root, _ := os.UserConfigDir()
	folder = filepath.Join(root, "PocketOBS")
	os.MkdirAll(folder, 0700)
	l, e := net.Listen("tcp4", "127.0.0.1:17891")
	if e != nil {
		openPC()
		return
	}
	if e = load("settings.dat", &cfg); e != nil && !os.IsNotExist(e) {
		problem("Не удалось прочитать settings.dat в %APPDATA%\\PocketOBS")
		return
	}
	configureRelease()
	if cfg.Key == "" {
		cfg.Key = key()
		if save("settings.dat", cfg) != nil {
			problem("Ошибка записи настроек")
			return
		}
	}
	if ip := phoneIP(); ip != "" {
		host := net.JoinHostPort(ip, "17892")
		if ln, err := net.Listen("tcp4", host); err == nil {
			ips = []string{host}
			go server(ln)
		}
	}
	go obsLoop()
	go twitch()
	go donations()
	openPC()
	server(l)
}
