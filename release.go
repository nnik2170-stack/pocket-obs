package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

type Distribution struct{ Twitch, Alerts string }

var release Distribution
var published bool

const tag = "\nPocketOBS-PUBLIC-ID-v1:"

func unpack(b []byte) (Distribution, bool) {
	var d Distribution
	i := bytes.LastIndex(b, []byte(tag))
	if i < 0 || len(b)-i > 512 {
		return d, false
	}
	if json.Unmarshal(b[i+len(tag):], &d) != nil || !d.valid() {
		return Distribution{}, false
	}
	return d, true
}
func (d Distribution) valid() bool {
	return (d.Twitch != "" || d.Alerts != "") && (d.Twitch == "" || regexp.MustCompile("^[a-zA-Z0-9]{10,64}$").MatchString(d.Twitch)) && (d.Alerts == "" || regexp.MustCompile("^[0-9]{1,20}$").MatchString(d.Alerts))
}
func binary() ([]byte, error) {
	p, e := os.Executable()
	if e != nil {
		return nil, e
	}
	return os.ReadFile(p)
}
func packaged(d Distribution) ([]byte, error) {
	if published || !d.valid() {
		return nil, fmt.Errorf("Проверь публичные Client ID")
	}
	b, e := binary()
	if e != nil {
		return nil, e
	}
	tail, _ := json.Marshal(d)
	return append(append(b, tag...), tail...), nil
}
func configureRelease() {
	b, _ := binary()
	release, published = unpack(b)
	if !published {
		return
	}
	if cfg.TID != release.Twitch {
		cfg.TToken = ""
	}
	if cfg.DID != release.Alerts {
		cfg.DToken = ""
	}
	cfg.TID = release.Twitch
	cfg.DID = release.Alerts
}
