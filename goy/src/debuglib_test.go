package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func runGoyLib(t *testing.T, bin, stdin string, args ...string) (string, int) {
	t.Helper()
	root := repoRoot(t)
	cmd := exec.Command(bin, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "JOYLIB="+root+":"+filepath.Join(root, "lib"))
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	t.Fatalf("run goy: %v\n%s", err, out)
	return "", -1
}

func TestDebugLibraryLeavesProgramNamesAlone(t *testing.T) {
	bin := goyTestBin(t)

	out, _ := runGoyLib(t, bin, strings.Join([]string{
		`1 "undeferror" sys.setopt.`,
		`0 "autoput" sys.setopt.`,
		`"debug.joy" include.`,
		`putln.`,
	}, "\n")+"\n")
	if !strings.Contains(out, "definition needed for putln") {
		t.Fatalf("debug.joy made putln global: out=%q", out)
	}

	out, _ = runGoyLib(t, bin, strings.Join([]string{
		`1 "undeferror" sys.setopt.`,
		`0 "autoput" sys.setopt.`,
		`"debug.joy" include.`,
		`_inilib.`,
	}, "\n")+"\n")
	if !strings.Contains(out, "definition needed for _inilib") {
		t.Fatalf("debug.joy loaded inilib: out=%q", out)
	}

	out, _ = runGoyLib(t, bin, strings.Join([]string{
		`1 "undeferror" sys.setopt.`,
		`0 "autoput" sys.setopt.`,
		`"debug.joy" include.`,
		`setautoput.`,
	}, "\n")+"\n")
	if !strings.Contains(out, "definition needed for setautoput") {
		t.Fatalf("debug.joy loaded joy1 names: out=%q", out)
	}

	out, code := runGoyLib(t, bin, strings.Join([]string{
		`0 "autoput" sys.setopt.`,
		`"debug.joy" include.`,
		`DEFINE putln == "program-putln\n" io.putchars.`,
		`putln.`,
	}, "\n")+"\n")
	if code != 0 || out != "program-putln\n" {
		t.Fatalf("program could not define putln after debug.joy: code=%d out=%q", code, out)
	}
}
