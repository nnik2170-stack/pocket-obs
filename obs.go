package main

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"math"
	"sort"
	"strings"
	"time"
)

type M map[string]any
type Track struct {
	Name string
	Db   float64
	Mute bool
	Kind string
}
type Job struct {
	Op, Name string
	Db       float64
	Mute     bool
	Reply    chan string
}

var jobs = make(chan Job)
var frame string
var until time.Time

func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return base64.StdEncoding.EncodeToString(h[:])
}
func obsLoop() {
	for {
		c := config()
		set("obs", "Подключаюсь к OBS…")
		func() {
			defer func() {
				if recover() != nil {
					set("obs", "Связь с OBS прервана")
				}
			}()
			port, pass := c.Port, c.Password
			if !c.Manual {
				s := localOBS()
				if s.Port > 0 {
					port = s.Port
				}
				if s.Password != "" {
					pass = s.Password
				}
			}
			w, detail := dialOBS(port)
			if w == nil {
				set("obs", detail)
				return
			}
			set("diagnostic", "WebSocket · "+detail)
			defer w.Close()
			w.SetReadLimit(12 << 20)
			read := func() map[string]any {
				var m map[string]any
				w.SetReadDeadline(time.Now().Add(5 * time.Second))
				if w.ReadJSON(&m) != nil {
					panic("read")
				}
				return m
			}
			send := func(op int, d M) {
				w.SetWriteDeadline(time.Now().Add(3 * time.Second))
				if w.WriteJSON(M{"op": op, "d": d}) != nil {
					panic("write")
				}
			}
			var greeting M
			w.SetReadDeadline(time.Now().Add(4 * time.Second))
			if w.ReadJSON(&greeting) != nil || greeting["op"] != float64(0) {
				set("obs", "Нет приветствия OBS WebSocket 5 на "+detail+". Проверь порт и версию OBS.")
				return
			}
			hello := greeting["d"].(map[string]any)
			id := M{"rpcVersion": 1, "eventSubscriptions": (1 << 16) | 64}
			if a, ok := hello["authentication"].(map[string]any); ok {
				id["authentication"] = hash(hash(pass+a["salt"].(string)) + a["challenge"].(string))
			} else {
				set("obs", "Включи защиту паролем WebSocket в OBS")
				return
			}
			send(1, id)
			var answer M
			if w.ReadJSON(&answer) != nil || answer["op"] != float64(2) {
				set("obs", "OBS доступен на "+detail+". Проверь пароль WebSocket и нажми «Сохранить».")
				return
			}
			set("live", nil)
			set("obs", "OK")
			seq := 0
			call := func(name string, args M) (M, string) {
				seq++
				rid := fmt.Sprint(seq)
				if args == nil {
					args = M{}
				}
				send(6, M{"requestId": rid, "requestType": name, "requestData": args})
				end := time.Now().Add(5 * time.Second)
				for time.Now().Before(end) {
					msg := read()
					d := msg["d"].(map[string]any)
					if msg["op"] == float64(5) {
						ev, _ := d["eventData"].(map[string]any)
						switch d["eventType"] {
						case "ReplayBufferSaved":
							set("clip", ev["savedReplayPath"])
						case "InputVolumeMeters":
							levels := M{}
							inputs, _ := ev["inputs"].([]any)
							for _, raw := range inputs {
								x := raw.(map[string]any)
								peak := 0.
								for _, ch := range x["inputLevelsMul"].([]any) {
									v := ch.([]any)
									if len(v) > 1 {
										peak = math.Max(peak, v[1].(float64))
									}
								}
								levels[x["inputName"].(string)] = math.Max(0, math.Min(100, (60+20*math.Log10(math.Max(peak, 0.001)))*100/60))
							}
							set("levels", levels)
						}
						continue
					}
					if d["requestId"] != rid {
						continue
					}
					status := d["requestStatus"].(map[string]any)
					if status["result"] != true {
						return nil, fmt.Sprintf("%s · OBS %v %v", name, status["code"], status["comment"])
					}
					data, _ := d["responseData"].(map[string]any)
					return data, ""
				}
				panic("timeout")
			}
			var list, video, slow, profile time.Time
			var scene string
			var tracks []Track
			var active bool
			for {
				now := time.Now()
				if now.After(profile) {
					param := func(section, name string) string {
						data, _ := call("GetProfileParameter", M{"parameterCategory": section, "parameterName": name})
						val, _ := data["parameterValue"].(string)
						if val == "" {
							val, _ = data["defaultParameterValue"].(string)
						}
						return val
					}
					category := "SimpleOutput"
					if strings.EqualFold(param("Output", "Mode"), "Advanced") {
						category = "AdvOut"
					}
					set("seconds", param(category, "RecRBTime"))
					profile = now.Add(8 * time.Second)
				}
				if now.After(slow) {
					if n := config(); n.Manual != c.Manual || n.Port != c.Port || n.Password != c.Password {
						return
					}
					stream, _ := call("GetStreamStatus", nil)
					set("live", stream["outputActive"])
					set("duration", stream["outputDuration"])
					rb, err := call("GetReplayBufferStatus", nil)
					active = rb["outputActive"] == true
					set("buffer", active)
					set("bufferError", err)
					scenes, _ := call("GetSceneList", nil)
					scene, _ = scenes["currentProgramSceneName"].(string)
					set("scene", scene)
					names := []string{}
					rows, _ := scenes["scenes"].([]any)
					for i := len(rows) - 1; i >= 0; i-- {
						names = append(names, rows[i].(map[string]any)["sceneName"].(string))
					}
					set("scenes", names)
					slow = now.Add(time.Second)
				}
				if now.After(list) {
					data, _ := call("GetInputList", nil)
					rows, _ := data["inputs"].([]any)
					tracks = []Track{}
					for _, row := range rows {
						x := row.(map[string]any)
						n := x["inputName"].(string)
						a := M{"inputName": n}
						vol, e := call("GetInputVolume", a)
						if e != "" {
							continue
						}
						mute, e := call("GetInputMute", a)
						if e != "" {
							continue
						}
						kind, _ := x["inputKind"].(string)
						tracks = append(tracks, Track{n, vol["inputVolumeDb"].(float64), mute["inputMuted"] == true, kind})
					}
					sort.SliceStable(tracks, func(i, j int) bool { return tracks[i].Name < tracks[j].Name })
					channels := mixer(config(), tracks)
					mu.Lock()
					state["channels"] = channels
					state["mic"] = channels[2]
					state["tracks"] = tracks
					mu.Unlock()
					list = now.Add(1500 * time.Millisecond)
				}
				mu.Lock()
				watch := now.Before(until)
				mu.Unlock()
				if watch && scene != "" && now.After(video) {
					shot, e := call("GetSourceScreenshot", M{"sourceName": scene, "imageFormat": "jpg", "imageWidth": 640, "imageCompressionQuality": 60})
					mu.Lock()
					frame, _ = shot["imageData"].(string)
					state["videoError"] = e
					mu.Unlock()
					video = now.Add(200 * time.Millisecond)
				}
				select {
				case j := <-jobs:
					err := "Неизвестная команда"
					switch j.Op {
					case "startStream", "stopStream":
						current, e := call("GetStreamStatus", nil)
						on, known := current["outputActive"].(bool)
						start := j.Op == "startStream"
						switch {
						case e != "" || !known:
							err = "Не удалось проверить статус эфира в OBS"
						case on == start:
							err = "Статус эфира уже изменился"
						default:
							op := "StopStream"
							if start {
								op = "StartStream"
							}
							_, err = call(op, nil)
						}
						slow = time.Time{}
					case "setupReplay":
						err = setupReplay(call)
						profile = time.Time{}
					case "scene":
						_, err = call("SetCurrentProgramScene", M{"sceneName": j.Name})
						slow = time.Time{}
					case "start":
						_, err = call("StartReplayBuffer", nil)
						slow = time.Time{}
					case "clip":
						if active {
							_, err = call("SaveReplayBuffer", nil)
						} else {
							err = "Запусти буфер повтора"
						}
					case "mute", "volume":
						for _, t := range tracks {
							if t.Name == j.Name {
								if j.Op == "mute" {
									_, err = call("SetInputMute", M{"inputName": j.Name, "inputMuted": j.Mute})
								} else {
									_, err = call("SetInputVolume", M{"inputName": j.Name, "inputVolumeDb": math.Max(-100, math.Min(12, j.Db))})
								}
								list = time.Time{}
								break
							}
						}
					}
					j.Reply <- err
				case <-time.After(75 * time.Millisecond):
					// Drain events even when the preview is closed.
					if !watch || now.Before(video) {
						_, _ = call("GetVersion", nil)
					}
				}
			}
		}()
		mu.Lock()
		frame = ""
		state["live"] = false
		state["levels"] = M{}
		mu.Unlock()
		time.Sleep(2500 * time.Millisecond)
	}
}

func setupReplay(call func(string, M) (M, string)) string {
	for _, op := range []string{"GetStreamStatus", "GetRecordStatus", "GetReplayBufferStatus"} {
		d, e := call(op, nil)
		if e != "" && op != "GetReplayBufferStatus" {
			return e
		}
		if d["outputActive"] == true {
			return "Сначала заверши эфир, запись и буфер повтора."
		}
	}
	output, e := call("GetProfileParameter", M{"parameterCategory": "Output", "parameterName": "Mode"})
	if e != "" {
		return e
	}
	cat := "SimpleOutput"
	if strings.EqualFold(fmt.Sprint(output["parameterValue"]), "advanced") {
		cat = "AdvOut"
	}
	read := func(k string) (M, string) {
		return call("GetProfileParameter", M{"parameterCategory": cat, "parameterName": k})
	}
	write := func(k string, v any) string {
		_, err := call("SetProfileParameter", M{"parameterCategory": cat, "parameterName": k, "parameterValue": v})
		return err
	}
	before, e := read("RecRBTime")
	if e != "" {
		return e
	}
	if e = write("RecRBTime", "120"); e != "" {
		return e
	}
	if e = write("RecRB", "true"); e != "" {
		if r := write("RecRBTime", before["parameterValue"]); r != "" {
			return "Проверь длительность буфера в OBS. " + r
		}
		return e
	}
	for k, v := range map[string]string{"RecRB": "true", "RecRBTime": "120"} {
		d, err := read(k)
		if err != "" || d["parameterValue"] != v {
			return "Проверь параметры буфера в OBS вручную."
		}
	}
	return "Буфер настроен на 120 секунд. Перезапусти OBS и нажми «Запустить буфер»."
}
