package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var (
	goyBuildOnce sync.Once
	goyBuildPath string
	goyBuildErr  error
)

func goyTestBin(t *testing.T) string {
	t.Helper()
	goyBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "goy-shebang")
		if err != nil {
			goyBuildErr = err
			return
		}
		goyBuildPath = filepath.Join(dir, "goy")
		cmd := exec.Command("go", "build", "-o", goyBuildPath, ".")
		out, err := cmd.CombinedOutput()
		if err != nil {
			goyBuildErr = err
			goyBuildPath = strings.TrimSpace(string(out))
		}
	})
	if goyBuildErr != nil {
		t.Fatalf("build goy: %v\n%s", goyBuildErr, goyBuildPath)
	}
	return goyBuildPath
}

func runGoy(t *testing.T, bin, dir, stdin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "JOYLIB=")
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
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

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestShebangLineIsSkipped(t *testing.T) {
	bin := goyTestBin(t)
	dir := t.TempDir()
	script := writeScript(t, dir, "hello.joy", "#!"+bin+"\n"+
		"0 \"autoput\" sys.setopt.\n"+
		"\"A\" io.putchars.\n"+
		"#! not a shell escape\n"+
		"\"B\\n\" io.putchars.\n")
	// putchars is suppressed while an include is on the input stack, so the
	// included file leaves a value for the main file to print.
	writeScript(t, dir, "inc.joy", "#!/usr/bin/env goy\n1 2 + .\n")

	out, code := runGoy(t, script, dir, "")
	if code != 0 || out != "AB\n" {
		t.Fatalf("direct shebang code=%d out=%q", code, out)
	}

	main := writeScript(t, dir, "main.joy", "#!"+bin+"\n"+
		"\"inc.joy\" include.\n"+
		"\"Z\\n\" io.putchars.\n")
	out, code = runGoy(t, bin, dir, "", main)
	if code != 0 || out != "3\nZ\n" {
		t.Fatalf("include shebang code=%d out=%q", code, out)
	}
	if strings.Contains(out, "shell:") {
		t.Fatalf("shebang was treated as a shell escape: %q", out)
	}
}

func TestFileAbortExitsNonZeroButContinues(t *testing.T) {
	bin := goyTestBin(t)
	dir := t.TempDir()
	script := writeScript(t, dir, "bad.joy",
		"0 \"autoput\" sys.setopt.\n"+
			"1 + .\n"+
			"\"after-error\\n\" io.putchars.\n"+
			"sys.abort.\n"+
			"\"after-abort\\n\" io.putchars.\n"+
			"sys.quit.\n")
	out, code := runGoy(t, bin, dir, "", script)
	if code != 1 {
		t.Fatalf("exit %d, want 1; out=%q", code, out)
	}
	if !strings.Contains(out, "run time error:") || !strings.Contains(out, "after-error\n") || !strings.Contains(out, "after-abort\n") {
		t.Fatalf("file should report the error and keep going: %q", out)
	}

	clean := writeScript(t, dir, "ok.joy", "0 \"autoput\" sys.setopt.\n\"ok\\n\" io.putchars.\n")
	out, code = runGoy(t, bin, dir, "", clean)
	if code != 0 || out != "ok\n" {
		t.Fatalf("clean file code=%d out=%q", code, out)
	}
}

func TestStdinErrorStillExitsZero(t *testing.T) {
	bin := goyTestBin(t)
	dir := t.TempDir()
	out, code := runGoy(t, bin, dir, "1 + .\n\"after\\n\" io.putchars.\n")
	if code != 0 {
		t.Fatalf("repl exit %d, want 0; out=%q", code, out)
	}
	if !strings.Contains(out, "run time error:") || !strings.Contains(out, "after\n") {
		t.Fatalf("repl should keep reading: %q", out)
	}
}

func TestArgvKeepsShellStrings(t *testing.T) {
	bin := goyTestBin(t)
	dir := t.TempDir()
	script := writeScript(t, dir, "args.joy",
		"0 \"autoput\" sys.setopt.\n"+
			"sys.argv rest [io.putchars \" \" io.putchars] comb.step.\n"+
			"\"\\n\" io.putchars.\n")
	out, code := runGoy(t, bin, dir, "", script, "one", "two")
	if code != 0 {
		t.Fatalf("exit %d out=%q", code, out)
	}
	if out != "one two \n" {
		t.Fatalf("argv = %q, want the shell strings", out)
	}
	abs := filepath.Join(dir, "one")
	if strings.Contains(out, abs) {
		t.Fatalf("argv absolutized a script argument: %q", out)
	}
}
