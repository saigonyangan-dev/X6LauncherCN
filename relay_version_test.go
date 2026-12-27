package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRelayVersionFromEnvAndFallback(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	script := filepath.Join(filepath.Dir(file), "build", "relay-version.sh")
	run := func(env []string) (string, string, string) {
		t.Helper()
		cmd := exec.Command("sh", script)
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", env, err, out)
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) < 3 {
			t.Fatalf("output %q", out)
		}
		return lines[len(lines)-3], lines[len(lines)-2], lines[len(lines)-1]
	}

	ver, short, filever := run([]string{"RELAY_VERSION=relay-v0.1.31", "GITHUB_REF_NAME="})
	if ver != "v0.1.31-relay" || short != "0.1.31" || filever != "0.1.31.0" {
		t.Fatalf("from relay-v tag: %s %s %s", ver, short, filever)
	}
	ver, short, filever = run([]string{"RELAY_VERSION=0.1.32d", "GITHUB_REF_NAME="})
	if ver != "v0.1.32d-relay" || short != "0.1.32d" || filever != "0.1.32.0" {
		t.Fatalf("letter revision: %s %s %s", ver, short, filever)
	}
}
