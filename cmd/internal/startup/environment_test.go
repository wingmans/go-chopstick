package startup

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/outbound"
)

func unset(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		t.Setenv(key, "")

		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSettingPriorityAndWarnings(t *testing.T) {
	const (
		key = "CHOP_EDGAR_FROM_YEAR"
		old = "EDGAR_FROM_YEAR"
	)
	unset(t, key, old)

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(key+"=2024\n"+old+"=2020\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var warnings bytes.Buffer

	env, err := Load(path, &warnings)
	if err != nil {
		t.Fatal(err)
	}

	if got := env.Value(key, "1994"); got != "2024" {
		t.Fatalf("file year = %q", got)
	}

	if _, ok := os.LookupEnv(key); ok {
		t.Fatal("project setting leaked into process environment")
	}

	t.Setenv(old, " 2025 ")

	for range 2 {
		if got := env.Value(key, "1994"); got != "2025" {
			t.Fatalf("process alias = %q", got)
		}
	}

	if strings.Count(warnings.String(), "warning:") != 1 || strings.Contains(warnings.String(), "2025") {
		t.Fatalf("unexpected deprecation output %q", warnings.String())
	}

	t.Setenv(key, "2026")

	if got := env.Value(key, "1994"); got != "2026" {
		t.Fatalf("canonical year = %q", got)
	}

	t.Setenv(key, "")

	if got := env.Value(key, "1994"); got != "" {
		t.Fatalf("explicit empty year became %q", got)
	}
}

func TestGatewaySourceOrderAndAuthentication(t *testing.T) {
	unset(t, "CHOP_DATA_DIR", "CHOPSTICK_DATA_DIR", outbound.GatewayURLEnv, outbound.GatewayUserEnv, outbound.GatewayPassEnv)
	root := t.TempDir()

	run := filepath.Join(root, "run")
	if err := os.Mkdir(run, 0o700); err != nil {
		t.Fatal(err)
	}

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			if r.Header.Get("Authorization") != "" {
				t.Error("health check sent credentials")
			}

			return
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != "file-user" || pass != "generated-pass" {
			t.Error("wrong authentication")
		}

		switch r.Host {
		case "chopstick.invalid":
			w.WriteHeader(http.StatusForbidden)
		case "fixture.invalid":
			w.WriteHeader(http.StatusOK)
		default:
			t.Error("unexpected request")
		}
	}))
	defer gateway.Close()

	t.Setenv(outbound.GatewayURLEnv, gateway.URL)

	local := filepath.Join(root, ".env")

	content := "CHOP_DATA_DIR=" + root + "\nCHOP_OUTBOUND_GATEWAY_USER=file-user\nCHOP_OUTBOUND_GATEWAY_URL=invalid\n"
	if err := os.WriteFile(local, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	generated := "CHOP_OUTBOUND_GATEWAY_USER=ignored\nCHOP_OUTBOUND_GATEWAY_PASS=generated-pass\nCHOP_DATA_DIR=ignored\n"
	if err := os.WriteFile(filepath.Join(run, "outbound-gateway.env"), []byte(generated), 0o600); err != nil {
		t.Fatal(err)
	}

	env, err := Load(local, nil)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := env.Gateway(env.DataDir())
	if err != nil {
		t.Fatal(err)
	}

	if _, exists := os.LookupEnv(outbound.GatewayPassEnv); exists {
		t.Fatal("credentials leaked into process environment")
	}

	t.Setenv(outbound.GatewayURLEnv, "invalid")

	if err := outbound.CheckGateway(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}

	client := outbound.NewClient(cfg, time.Second)
	defer client.CloseIdleConnections()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://fixture.invalid/", nil)
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}

	for _, secret := range []string{"file-user", "generated-pass"} {
		if strings.Contains(fmt.Sprintf("%+v %#v %+v %#v", cfg, cfg, env, env), secret) {
			t.Fatal("diagnostic contains credentials")
		}
	}
}

func TestInvalidSettingsDoNotExposeValues(t *testing.T) {
	t.Parallel()

	const secret = "private-value"
	for _, cfg := range []outbound.Config{
		{GatewayURL: "http://user:" + secret + "@host"},
		{GatewayURL: "http://" + secret + "%ZZ"},
		{Password: secret},
	} {
		if err := cfg.Validate(); err == nil || strings.Contains(err.Error(), secret) {
			t.Fatal("expected a redacted gateway error")
		}
	}

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("invalid "+secret), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path, nil); err == nil || strings.Contains(err.Error(), secret) {
		t.Fatal("expected a redacted file error")
	}
}
