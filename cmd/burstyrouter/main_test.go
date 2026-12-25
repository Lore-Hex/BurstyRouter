package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// The names below are what existing installs, scripts and dashboards use.
func TestKeepsBurstyNames(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "burstyrouter.exe")
	if out, err := exec.Command("go", "build", "-ldflags", "-X main.version=v9.9.9", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/models") {
			_, _ = io.WriteString(w, `{"object":"list","data":[{"id":"m","object":"model"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"1","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}]}`)
	}))
	defer local.Close()
	// Nothing of the user's own setup may reach the program, or be changed by it.
	home := t.TempDir()
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name := strings.ToUpper(entry)
		return slices.ContainsFunc([]string{"BURSTY_", "ALLROUTER_", "TRUSTEDROUTER_", "XDG_", "OLLAMA_", "HOME=", "USERPROFILE="}, func(prefix string) bool {
			return strings.HasPrefix(name, prefix)
		})
	})
	env = append(env, "HOME="+home, "USERPROFILE="+home, "BURSTY_LISTEN=127.0.0.1:0", "BURSTY_LOCAL_URL="+local.URL, "BURSTY_TOKEN=secret", "BURSTY_CLOUD=off")
	if err := os.Mkdir(filepath.Join(home, ".bursty"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".bursty", "state.json"), []byte(`{"saved_usd_micro":1250000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	run := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = env
		return cmd
	}

	if out, err := run("-version").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "v9.9.9" {
		t.Errorf("-version = %q, %v", out, err)
	}
	out, err := run("-help").CombinedOutput()
	help := strings.ReplaceAll(string(out), home, "") // default paths are not names
	if err != nil || strings.Contains(strings.ToLower(help), "allrouter") || !strings.HasPrefix(help, `Usage: burstyrouter [flags]
       burstyrouter claude [flags] [-- args...]
       burstyrouter codex  [flags] [-- args...]
       burstyrouter doctor [flags]
`) {
		t.Errorf("-help does not use BurstyRouter's names: %v\n%s", err, help)
	}
	for _, name := range strings.Fields(`ALIASES BURST_FALLBACK_MODEL BURST_ON_ERROR CLOUD LISTEN LOCAL_MAX_CONCURRENCY
		LOCAL_QUEUE_WAIT LOCAL_SLOW_AFTER LOCAL_URL MAX_CLOUD_SPEND SAVINGS_REFERENCE SSE_BATCH_MAX_BYTES
		SSE_BATCH_WINDOW STATE_FILE TOKEN TR_BASE_URL TR_CATALOG_URL`) {
		flag := strings.ReplaceAll(strings.ToLower(name), "_", "-")
		if name == "ALIASES" {
			flag = "alias"
		}
		if !regexp.MustCompile(`(?m)^  -` + flag + `\n.*\n      \(env BURSTY_` + name + `[,)]`).MatchString(help) {
			t.Errorf("-help does not name BURSTY_%s for -%s", name, flag)
		}
	}

	if !regexp.MustCompile(`(?m)^  -tr-api-key\n.*\n      \(env TRUSTEDROUTER_API_KEY[,)]`).MatchString(help) {
		t.Error("-help does not name TRUSTEDROUTER_API_KEY for -tr-api-key")
	}

	// The program chooses a free port and prints its address last.
	cmd := run()
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	var printed, base string
	for lines := bufio.NewScanner(stderr); base == "" && lines.Scan(); {
		printed += lines.Text() + "\n"
		if address, ok := strings.CutPrefix(lines.Text(), "Point your tools at "); ok {
			base = strings.TrimSuffix(address, "/v1")
		}
	}
	if base == "" || !slices.Contains(strings.Split(printed, "\n"), "BurstyRouter v9.9.9") {
		t.Fatalf("no address or name in what the program printed:\n%s", printed)
	}
	go func() { _, _ = io.Copy(io.Discard, stderr) }()

	call := func(method, path, token, body string) (*http.Response, string) {
		req, _ := http.NewRequestWithContext(ctx, method, base+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err.Error()
		}
		defer resp.Body.Close()
		text, _ := io.ReadAll(resp.Body)
		return resp, string(text)
	}
	if resp, body := call(http.MethodGet, "/healthz", "", ""); resp == nil || resp.StatusCode != http.StatusOK || resp.Header.Get("X-Bursty-Proxy") != "burstyrouter" {
		t.Errorf("health answer = %v %s", resp, body)
	}
	resp, body := call(http.MethodPost, "/v1/chat/completions", "secret", `{"model":"m","messages":[{"role":"user","content":"hi"}]}`)
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("chat response = %v %s", resp, body)
	}
	for header, want := range map[string]string{
		"X-Bursty-Route": "local", "X-Bursty-Reason": "policy",
		"X-Bursty-Saved-Usd": "1.250000", // from the state file in ~/.bursty
	} {
		if got := resp.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	var answer, block map[string]any // a map, because keys must match exactly
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatalf("%v in %s", err, body)
	}
	if block, _ = answer["bursty"].(map[string]any); block["route"] != "local" || block["reason"] != "policy" {
		t.Errorf("no bursty block in %s", body)
	}

	dashboard, err := os.ReadFile("../../docs/grafana-dashboard.json")
	if err != nil {
		t.Fatal(err)
	}
	_, metrics := call(http.MethodGet, "/metrics", "secret", "")
	for _, name := range []string{"bursty_cloud_spend_usd_total", "bursty_in_flight_local", "bursty_route_total", "bursty_saved_usd_total"} {
		if n := len(regexp.MustCompile(`\b`+name+`\b`).FindAll(dashboard, -1)); n != 1 {
			t.Errorf("%s is in the dashboard %d times", name, n)
		}
	}
	for _, name := range []string{
		"bursty_cloud_spend_usd_total", "bursty_in_flight_local", "bursty_saved_usd_total", "bursty_requests_total", "bursty_usage_unknown_total",
		`bursty_route_total{route="local"} 1`, `bursty_route_total{route="trustedrouter"} 0`,
		`bursty_bursts_total{reason="full"}`, `bursty_bursts_total{reason="error"}`, `bursty_bursts_total{reason="skipped_unmapped"}`,
		`bursty_bursts_total{reason="slow"}`, `bursty_bursts_total{reason="context"}`,
		`bursty_cloud_blocked_total{reason="budget"}`, `bursty_cloud_blocked_total{reason="mode"}`,
		`bursty_local_tokens_total{kind="prompt"}`, `bursty_local_tokens_total{kind="completion"}`} {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `(?:[{ ]|$)`).MatchString(metrics) {
			t.Errorf("no metric %s", name)
		}
	}
	if strings.Contains(strings.ToLower(metrics+string(dashboard)), "allrouter") {
		t.Errorf("a wrong name in the dashboard or in the metrics:\n%s", metrics)
	}

	if _, stats := call(http.MethodGet, "/stats", "secret", ""); !regexp.MustCompile(`"cloud_mode": ?"off"`).MatchString(stats) {
		t.Errorf("BURSTY_CLOUD=off is not in effect: %s", stats)
	}
	if resp, _ := call(http.MethodGet, "/stats", "wrong", ""); resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("with a wrong token: %v", resp)
	}
}
