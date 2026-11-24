package cms_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testrunner = "cms/testrunner.mjs"

func invokeCMS(t *testing.T, env map[string]string, command, jsonArg string) string {
	t.Helper()

	root := repoRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	args := []string{filepath.Join(root, testrunner), command}
	if jsonArg != "" {
		args = append(args, jsonArg)
	}

	cmd := exec.CommandContext(ctx, "node", args...)
	cmd.Dir = root
	cmd.Env = envWithoutKeys("SMTP_USER", "SMTP_PASS", "BOOKING_TO")
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("cms %s: %v\nstderr: %s", command, err, stderr.String())
	}
	return strings.TrimSpace(string(out))
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, testrunner)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root not found (missing " + testrunner + ")")
		}
		dir = parent
	}
}

func envWithoutKeys(keys ...string) []string {
	skip := map[string]struct{}{}
	for _, key := range keys {
		skip[key] = struct{}{}
	}
	var env []string
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, ok := skip[key]; ok {
			continue
		}
		env = append(env, entry)
	}
	return env
}
