package maintenance

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestUpstreamProbeReportsHTTPStatusThroughGateway(t *testing.T) {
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

	var results []UpstreamProbe

	client := outbound.NewClient(outbound.Config{GatewayURL: gateway.URL, Username: "probe-user", Password: "probe-password"}, 5*time.Second)
	ProbeUpstreams(t.Context(), client, []string{
		"https://configured.example/ready",
		"https://configured.example/unavailable",
	}, "test admin@example.com", func(probe UpstreamProbe) { results = append(results, probe) })

	if len(results) != 2 || !results[0].OK || results[1].OK ||
		!strings.Contains(results[1].Detail, "returned HTTP 502 via the gateway") {
		t.Fatalf("upstream probe results = %+v", results)
	}
}
