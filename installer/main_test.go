package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafe(t *testing.T) {
	for _, p := range []string{"../bad", "/root", "mods/../../bad", "C:/a", "mods/a:b", "mods/a\\b", "mods/CON.txt", "mods/test ", "mods/..", "mods/a//b", "mods/NUL", "mods/COM¹"} {
		if safe(p) == nil {
			t.Errorf("accepted %q", p)
		}
	}
	for _, p := range []string{"mods/file.jar", "config/directory/тест.json", "resourcepacks/a+b.zip"} {
		if safe(p) != nil {
			t.Errorf("rejected %q", p)
		}
	}
}
func TestOriginal(t *testing.T) {
	var l Lock
	if e := json.Unmarshal(lockData, &l); e != nil {
		t.Fatal(e)
	}
	base := os.Getenv("JWR_BASE_CLIENT")
	if base == "" {
		base = "../../original/base.mrpack"
	}
	if _, e := os.Stat(base); os.IsNotExist(e) {
		t.Skip("official base archive absent; set JWR_BASE_CLIENT for full integration test")
	}
	if e := verify(base, l.BaseClient); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(base)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	works, e := plan(&z.Reader, l)
	if e != nil {
		t.Fatal(e)
	}
	mods, downloads, ov := 0, 0, 0
	for _, w := range works {
		if strings.HasPrefix(w.Rel, "mods/") && strings.HasSuffix(w.Rel, ".jar") {
			mods++
		}
		if w.Override == nil {
			downloads++
		} else {
			ov++
		}
	}
	if mods != 112 || downloads != 98 || ov != 242 {
		t.Fatalf("mods=%d downloads=%d overrides=%d", mods, downloads, ov)
	}
	t.Logf("mods=%d downloads=%d overrides=%d", mods, downloads, ov)
}
func TestExclusive(t *testing.T) {
	p := t.TempDir()
	a, b := filepath.Join(p, "a"), filepath.Join(p, "b")
	if e := os.WriteFile(a, []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(b, []byte("original"), 0600); e != nil {
		t.Fatal(e)
	}
	if copyExclusive(a, b, nil) == nil {
		t.Fatal("overwrote")
	}
	data, _ := os.ReadFile(b)
	if string(data) != "original" {
		t.Fatal("modified destination")
	}
	if assertNew(p) == nil {
		t.Fatal("existing directory allowed")
	}
}
