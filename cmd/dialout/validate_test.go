package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The variables the example config reads; a developer's shell may have real ones set.
var exampleVars = []string{"DIALOUT_MCP_TOKEN", "GEMINI_API_KEY", "INBOX_NOTIFY_TOKEN", "TWILIO_ACCOUNT_SID",
	"TWILIO_API_KEY_SECRET", "TWILIO_API_KEY_SID", "TWILIO_AUTH_TOKEN", "XAI_API_KEY"}

// copyExamples puts a fresh copy of the start-here config and the secrets example in a folder, as an
// installer does in steps 2 and 3, and returns the config's path.
func copyExamples(t *testing.T, edit func(cfg, secrets string) (string, string)) string {
	t.Helper()
	for _, k := range exampleVars {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	cfg, err := os.ReadFile(filepath.Join("..", "..", "examples", "ringdown.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	sec, err := os.ReadFile(filepath.Join("..", "..", "examples", "secrets.env.example"))
	if err != nil {
		t.Fatal(err)
	}
	c, s := string(cfg), string(sec)
	if edit != nil {
		c, s = edit(c, s)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "secrets.env"), []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "dialout.yaml")
	if err := os.WriteFile(path, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// runValidate runs the command and returns its exit code and what it printed.
func runValidate(t *testing.T, args ...string) (int, string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	code := cmdValidate(args)
	os.Stdout = stdout
	w.Close()
	out, _ := io.ReadAll(r)
	return code, string(out)
}

// TestValidateListsEveryProblemAtOnce: a fresh copy of the examples fails with the short MCP token
// and every placeholder in one report (a cold install test, 2026-11-30, needed two runs to see them).
func TestValidateListsEveryProblemAtOnce(t *testing.T) {
	code, out := runValidate(t, "-config", copyExamples(t, nil))
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	for _, want := range []string{"server.mcp_token must be at least 32 characters", "twilio.account_sid is a placeholder",
		"twilio.api_key_secret is a placeholder", "tunnel.hostname", "twilio.from"} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
}

// TestValidatePassShowsOwnerPerCall: with the token set and placeholders allowed, the PASS line
// shows the owner and the shared-line setting, and says the keys were not checked with vendors.
func TestValidatePassShowsOwnerPerCall(t *testing.T) {
	path := copyExamples(t, func(cfg, secrets string) (string, string) {
		cfg = strings.Replace(cfg, "# owner_per_call: true", "owner_per_call: true", 1)
		secrets = strings.Replace(secrets, "DIALOUT_MCP_TOKEN=replace-me", "DIALOUT_MCP_TOKEN="+strings.Repeat("ab", 32), 1)
		return cfg, secrets
	})
	code, out := runValidate(t, "-config", path, "-allow-placeholders")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "owner per call on") || !strings.Contains(out, "no key is checked with its vendor") {
		t.Errorf("PASS output:\n%s", out)
	}
}

// TestValidateChecksTwilioIDForm: a made-up Account SID or API key SID fails, placeholders allowed
// or not (a cold install test, 2026-11-30: "PLACEHOLDER" passed as an Account SID).
func TestValidateChecksTwilioIDForm(t *testing.T) {
	path := copyExamples(t, func(cfg, secrets string) (string, string) {
		secrets = strings.Replace(secrets, "DIALOUT_MCP_TOKEN=replace-me", "DIALOUT_MCP_TOKEN="+strings.Repeat("ab", 32), 1)
		secrets = strings.Replace(secrets, "TWILIO_ACCOUNT_SID=AC00000000000000000000000000000000", "TWILIO_ACCOUNT_SID=PLACEHOLDER", 1)
		secrets = strings.Replace(secrets, "TWILIO_API_KEY_SID=SK00000000000000000000000000000000", "TWILIO_API_KEY_SID=SK123", 1)
		return cfg, secrets
	})
	code, out := runValidate(t, "-config", path, "-allow-placeholders")
	if code != 1 || !strings.Contains(out, "twilio.account_sid should be AC") || !strings.Contains(out, "twilio.api_key_sid should be SK") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}
