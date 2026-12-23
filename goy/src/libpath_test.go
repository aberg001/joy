package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultSearchPathOrder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("JOYLIB", "")

	got := includeSearchPaths("inilib.joy")
	want := []string{
		"inilib.joy",
		filepath.Join("lib", "inilib.joy"),
		filepath.Join(home, ".joy", "lib", "inilib.joy"),
		filepath.Join("/usr/lib/joy", "inilib.joy"),
	}
	if len(got) != len(want) {
		t.Fatalf("paths = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("paths = %q, want %q", got, want)
		}
	}
}

func TestJoylibReplacesDefaultPath(t *testing.T) {
	t.Setenv("JOYLIB", "/one:/two")
	got := includeSearchPaths("usrlib.joy")
	want := []string{
		filepath.Join("/one", "usrlib.joy"),
		filepath.Join("/two", "usrlib.joy"),
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("paths = %q, want %q", got, want)
	}
}

func TestAbsoluteIncludeIgnoresSearchPath(t *testing.T) {
	t.Setenv("JOYLIB", "/one")
	abs := filepath.Join(t.TempDir(), "script.joy")
	got := includeSearchPaths(abs)
	if len(got) != 1 || got[0] != abs {
		t.Fatalf("paths = %q, want [%q]", got, abs)
	}
}

func TestFindIncludeUsesLibDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("JOYLIB", "")
	t.Setenv("HOME", t.TempDir())
	if err := os.Mkdir("lib", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("lib", "inilib.joy"), []byte("1.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := findIncludeFile("inilib.joy")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("lib", "inilib.joy") {
		t.Fatalf("found %q", got)
	}
}
