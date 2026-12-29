package main

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

var client = http.Client{Timeout: 9 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func api(endpoint, token, id string, v any) string {
	req, _ := http.NewRequest("GET", endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if id != "" {
		req.Header.Set("Client-Id", id)
	}
	r, e := client.Do(req)
	if e != nil {
		return "Нет связи"
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Sprintf("HTTP %d · проверь авторизацию", r.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(v) != nil {
		return "Ошибка ответа API"
	}
	return ""
}
func pause(sec int, valid func() bool) {
	for i := 0; i < sec && valid(); i++ {
		time.Sleep(time.Second)
	}
}
func twitch() {
	for {
		c := config()
		valid := func() bool { return config().TToken == c.TToken }
		set("viewers", nil)
		set("chat", []M{})
		set("irc", "")
		set("twitch", "Подключи Twitch на ПК")
		if c.TToken == "" {
			pause(2, valid)
			continue
		}
		var user struct {
			Login  string
			Client string `json:"client_id"`
		}
		err := api("https://id.twitch.tv/oauth2/validate", c.TToken, "", &user)
		if err != "" || user.Login == "" || user.Client != c.TID {
			set("twitch", "Проверь Twitch · "+err)
			pause(20, valid)
			continue
		}
		if !valid() {
			continue
		}
		set("twitch", user.Login)
		stop := make(chan struct{})
		go chat(c, user.Login, stop)
		for i := 0; i < 180 && valid(); i++ {
			var data struct {
				Data []struct {
					Count int `json:"viewer_count"`
				}
			}
			e := api("https://api.twitch.tv/helix/streams?user_login="+user.Login, c.TToken, c.TID, &data)
			if e != "" {
				set("viewers", nil)
				set("twitch", e)
			} else {
				set("twitch", user.Login)
				n := 0
				if len(data.Data) > 0 {
					n = data.Data[0].Count
				}
				set("viewers", n)
			}
			pause(20, valid)
		}
		close(stop)
	}
}
func chat(c Config, login string, stop chan struct{}) {
	var lines []M
	for {
		select {
		case <-stop:
			return
		default:
		}
		set("irc", "Подключение…")
		func() {
			w, _, e := websocket.DefaultDialer.Dial("wss://irc-ws.chat.twitch.tv:443", nil)
			if e != nil {
				return
			}
			defer w.Close()
			done := make(chan struct{})
			defer close(done)
			go func() {
				select {
				case <-stop:
					w.Close()
				case <-done:
				}
			}()
			w.SetReadLimit(1 << 20)
			write := func(s string) {
				w.SetWriteDeadline(time.Now().Add(4 * time.Second))
				w.WriteMessage(1, []byte(s+"\r\n"))
			}
			for _, s := range []string{"PASS oauth:" + c.TToken, "NICK " + login, "CAP REQ :twitch.tv/commands twitch.tv/tags", "JOIN #" + login} {
				write(s)
			}
			for {
				w.SetReadDeadline(time.Now().Add(6 * time.Minute))
				_, buf, e := w.ReadMessage()
				if e != nil || config().TToken != c.TToken {
					return
				}
				for _, s := range strings.Split(string(buf), "\r\n") {
					if strings.HasPrefix(s, "PING ") {
						write("PONG " + s[5:])
						continue
					}
					tags := M{}
					if strings.HasPrefix(s, "@") {
						var t string
						t, s, _ = strings.Cut(s[1:], " ")
						for _, x := range strings.Split(t, ";") {
							a, b, _ := strings.Cut(x, "=")
							tags[a] = b
						}
					}
					fields := strings.Fields(s)
					if len(fields) < 2 {
						continue
					}
					switch fields[1] {
					case "JOIN", "ROOMSTATE", "366":
						set("irc", "В сети")
					case "RECONNECT":
						return
					case "PRIVMSG":
						_, msg, ok := strings.Cut(s, " :")
						if !ok {
							continue
						}
						name, _, _ := strings.Cut(strings.TrimPrefix(fields[0], ":"), "!")
						lines = append(lines, M{"name": name, "text": msg, "id": tags["id"]})
						if len(lines) > 100 {
							lines = lines[1:]
						}
					case "CLEARCHAT", "CLEARMSG":
						_, name, _ := strings.Cut(s, " :")
						next := []M{}
						for _, m := range lines {
							if fields[1] == "CLEARMSG" && m["id"] != tags["target-msg-id"] || fields[1] == "CLEARCHAT" && name != "" && name != m["name"] {
								next = append(next, m)
							}
						}
						lines = next
					default:
						continue
					}
					set("chat", append([]M{}, lines...))
				}
			}
		}()
		select {
		case <-stop:
			return
		case <-time.After(5 * time.Second):
		}
	}
}

type Donation struct {
	ID                          int64
	Username, Message, Currency string
	Amount                      json.Number
	Created                     string `json:"created_at"`
}

func donations() {
	for {
		c := config()
		valid := func() bool { return config().DToken == c.DToken }
		set("donations", []Donation{})
		set("da", "Подключи DonationAlerts на ПК")
		if c.DToken == "" {
			pause(2, valid)
			continue
		}
		var user struct{ Data struct{ ID int64 } }
		if err := api("https://www.donationalerts.com/api/v1/user/oauth", c.DToken, "", &user); err != "" || user.Data.ID == 0 {
			set("da", "Проверь DonationAlerts · "+err)
			pause(20, valid)
			continue
		}
		filename := fmt.Sprintf("alerts-%d.dat", user.Data.ID)
		var items []Donation
		load(filename, &items)
		set("donations", items)
		for valid() {
			var data struct{ Data []Donation }
			err := api("https://www.donationalerts.com/api/v1/alerts/donations", c.DToken, "", &data)
			if !valid() {
				break
			}
			if err != "" {
				set("da", err)
				pause(30, valid)
				continue
			}
			seen := map[int64]bool{}
			for _, d := range items {
				seen[d.ID] = true
			}
			next := append([]Donation{}, items...)
			for _, d := range data.Data {
				if !seen[d.ID] {
					next = append(next, d)
					seen[d.ID] = true
				}
			}
			sort.Slice(next, func(i, j int) bool { return next[i].ID > next[j].ID })
			if len(next) > 100 {
				next = next[:100]
			}
			status := "В сети"
			if len(next) != len(items) || len(next) > 0 && next[0].ID != items[0].ID {
				if save(filename, next) != nil {
					status = "Ошибка сохранения"
				} else {
					items = next
				}
			}
			set("donations", next)
			set("da", status)
			pause(10, valid)
		}
	}
}
