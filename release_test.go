package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelease(t *testing.T) {
	d := Distribution{"abc123456789", "123456"}
	b, e := packaged(d)
	if e != nil {
		t.Fatal(e)
	}
	v, ok := unpack(b)
	if !ok || v != d {
		t.Fatal(v)
	}
	if _, ok = unpack([]byte("junk")); ok {
		t.Fatal("unexpected distribution")
	}
}
func TestEnable(t *testing.T) {
	if !testLocal("127.0.0.1") {
		t.Skip()
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := obsFile()
	os.MkdirAll(filepath.Dir(p), 0700)
	raw := []byte(`{"server_enabled":false,"server_port":4449,"server_password":"local-test","other":9}`)
	os.WriteFile(p, raw, 0600)
	if !strings.Contains(enableOBS(), "Готово") {
		t.Fatal("enable")
	}
	c := localOBS()
	b, _ := os.ReadFile(p + ".pocket-backup")
	if !bytes.Equal(b, raw) || !c.Auth || !*c.Enabled || c.Port != 4449 || c.Password != "local-test" {
		t.Fatal("config or backup")
	}
}

func TestInstallerIDs(t *testing.T) {
	path := os.Getenv("TEST_SETUP")
	if path == "" {
		t.Skip()
	}
	b, err := os.ReadFile(path)
	d, ok := unpack(b)
	if err != nil || !ok || d.Twitch != os.Getenv("TEST_TWITCH") || d.Alerts != os.Getenv("TEST_ALERTS") || !bytes.Contains(b, page) {
		t.Fatal("installer metadata or UI mismatch")
	}
}
