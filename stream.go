package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const helix = "https://api.twitch.tv/helix/"
const signIn = "На ПК открой «Сервисы» и заново войди через Twitch для изменения названия."

type TitleEdit struct{ ID, Title string }

func twitchTitle(parent context.Context, c Config, edit *TitleEdit) M {
	if c.TToken == "" {
		return M{"error": signIn}
	}
	ctx, cancel := context.WithTimeout(parent, 7*time.Second)
	defer cancel()
	request := func(method, path string, body []byte) (*http.Response, string) {
		req, err := http.NewRequestWithContext(ctx, method, helix+path, bytes.NewReader(body))
		if err != nil {
			return nil, "Ошибка запроса"
		}
		req.Header.Set("Authorization", "Bearer "+c.TToken)
		req.Header.Set("Client-Id", c.TID)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, "Нет ответа Twitch. Перепроверь название."
		}
		if res.StatusCode == 401 || res.StatusCode == 403 {
			res.Body.Close()
			return nil, signIn
		}
		if res.StatusCode == 429 {
			res.Body.Close()
			return nil, "Слишком много запросов. Попробуй позже."
		}
		return res, ""
	}
	if edit != nil {
		title := strings.TrimSpace(edit.Title)
		if edit.ID == "" || title == "" || utf8.RuneCountInString(title) > 140 || strings.ContainsAny(title, "\r\n") {
			return M{"error": "Введи название от 1 до 140 символов"}
		}
		body, _ := json.Marshal(M{"title": title})
		res, e := request("PATCH", "channels?broadcaster_id="+url.QueryEscape(edit.ID), body)
		if e != "" {
			return M{"error": e}
		}
		defer res.Body.Close()
		if res.StatusCode != 204 {
			return M{"error": "Twitch не принял название. Проверь текст и права доступа."}
		}
		return M{"title": title}
	}
	get := func(path string) (M, string) {
		res, e := request("GET", path, nil)
		if e != "" {
			return nil, e
		}
		defer res.Body.Close()
		var reply struct{ Data []M }
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&reply) != nil || len(reply.Data) == 0 {
			return nil, "Не удалось получить данные Twitch"
		}
		return reply.Data[0], ""
	}
	u, e := get("users")
	if e != "" {
		return M{"error": e}
	}
	id, _ := u["id"].(string)
	if id == "" {
		return M{"error": signIn}
	}
	ch, e := get("channels?broadcaster_id=" + url.QueryEscape(id))
	if e != "" {
		return M{"error": e}
	}
	return M{"id": id, "login": u["login"], "title": ch["title"]}
}
