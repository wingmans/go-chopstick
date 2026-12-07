package maintenance

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/outbound"
)

func TestUpstreamProbeReportsHTTPStatusThroughGateway(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv(outbound.GatewayUserEnv, "probe-user")
	t.Setenv(outbound.GatewayPassEnv, "probe-password")

	gateway := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		user, password, ok := request.BasicAuth()
		if !ok || user != "probe-user" || password != "probe-password" || request.Host != "configured.example" {
			response.WriteHeader(http.StatusUnauthorized)

			return
		}

		if request.URL.Path == "/unavailable" {
			response.WriteHeader(http.StatusBadGateway)

			return
		}

		response.WriteHeader(http.StatusOK)
	}))
	defer gateway.Close()

	t.Setenv(outbound.GatewayURLEnv, gateway.URL)

	var results []UpstreamProbe

	ProbeUpstreams(t.Context(), []string{
		"https://configured.example/ready",
		"https://configured.example/unavailable",
	}, "test admin@example.com", func(probe UpstreamProbe) { results = append(results, probe) })

	if len(results) != 2 || !results[0].OK || results[1].OK ||
		!strings.Contains(results[1].Detail, "returned HTTP 502 via the gateway") {
		t.Fatalf("upstream probe results = %+v", results)
	}
}
