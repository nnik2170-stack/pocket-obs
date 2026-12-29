package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type OBSSettings struct {
	Password string `json:"server_password"`
	Auth     bool   `json:"auth_required"`
	Enabled  *bool  `json:"server_enabled"`
	Port     int    `json:"server_port"`
}

func obsFile() string {
	root, _ := os.UserConfigDir()
	return filepath.Join(root, "obs-studio", "plugin_config", "obs-websocket", "config.json")
}
func enableOBS() string {
	if !obsClosed() {
		return "Сначала полностью закрой OBS и повтори попытку."
	}
	path := obsFile()
	b, e := os.ReadFile(path)
	if e != nil {
		return "Запусти OBS хотя бы один раз. Для портативной версии включи WebSocket вручную."
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(b, &obj) != nil || obj == nil {
		return "Не удалось прочитать настройки OBS"
	}
	var pass string
	json.Unmarshal(obj["server_password"], &pass)
	if pass == "" {
		obj["server_password"], _ = json.Marshal(key() + key())
	}
	obj["server_enabled"] = json.RawMessage("true")
	obj["auth_required"] = json.RawMessage("true")
	data, _ := json.MarshalIndent(obj, "", "  ")
	if e = os.WriteFile(path+".pocket-backup", b, 0600); e != nil {
		return "Ошибка резервного копирования"
	}
	if e = os.WriteFile(path+".pocket-new", data, 0600); e != nil || !obsClosed() || os.Rename(path+".pocket-new", path) != nil {
		return "Не удалось сохранить настройки. Включи сервер вручную."
	}
	return "Готово. Запусти OBS для подключения."
}
func localOBS() OBSSettings {
	root, err := os.UserConfigDir()
	if err != nil {
		return OBSSettings{}
	}
	f, err := os.Open(filepath.Join(root, "obs-studio", "plugin_config", "obs-websocket", "config.json"))
	if err != nil {
		return OBSSettings{}
	}
	defer f.Close()
	var s OBSSettings
	if json.NewDecoder(f).Decode(&s) != nil || s.Port < 0 || s.Port > 65535 {
		return OBSSettings{}
	}
	return s
}
func dialOBS(preferred int) (*websocket.Conn, string) {
	settings := localOBS()
	ports := []int{preferred}
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second, Subprotocols: []string{"obswebsocket.json"}}
	var attempts []string
	var hint string
	for _, port := range ports {
		for _, host := range []string{"127.0.0.1", "::1"} {
			addr := net.JoinHostPort(host, fmt.Sprint(port))
			conn, res, err := dialer.Dial("ws://"+addr+"/", nil)
			if err == nil {
				return conn, addr
			}
			if res != nil {
				res.Body.Close()
				hint = fmt.Sprintf("Порт %d вернул HTTP %d вместо WebSocket. Сверь порт в OBS.", port, res.StatusCode)
			}
			if e, ok := err.(net.Error); ok && e.Timeout() {
				hint = fmt.Sprintf("Порт %d не ответил вовремя. Проверь сервер WebSocket в OBS.", port)
			}
			attempts = append(attempts, fmt.Sprintf("%s · %v", addr, err))
		}
	}
	set("diagnostic", strings.Join(attempts, " | "))
	if settings.Enabled != nil && !*settings.Enabled {
		return nil, "В настройках OBS сервер WebSocket выключен. Включи его и нажми «Применить»."
	}
	if hint != "" {
		return nil, hint
	}
	return nil, fmt.Sprintf("Нет подключения к OBS на портах %v. Запусти OBS на этом ПК, включи сервер WebSocket и сверь порт.", ports)
}
