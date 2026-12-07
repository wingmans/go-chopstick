package maintenance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"wingman.com/chopstick/internal/platform/outbound"
)

// UpstreamProbe reports whether one configured URL was reachable.
type UpstreamProbe struct {
	OK     bool
	Detail string
}

// ProbeUpstreams checks each configured URL and reports its result.
func ProbeUpstreams(ctx context.Context, addresses []string, userAgent string, report func(UpstreamProbe)) {
	if len(addresses) == 0 {
		return
	}

	client := outbound.NewClient(5 * time.Second)

	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	defer client.CloseIdleConnections()

	for _, address := range addresses {
		target, err := url.Parse(address)
		if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
			report(UpstreamProbe{Detail: "provide an HTTPS URL without embedded credentials"})

			continue
		}

		report(probeUpstream(ctx, client, target, userAgent))
	}
}

func probeUpstream(ctx context.Context, client *http.Client, target *url.URL, userAgent string) UpstreamProbe {
	label := target.Host + target.EscapedPath()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return UpstreamProbe{Detail: label + ": could not build request"}
	}

	request.Header.Set("User-Agent", userAgent)

	response, err := client.Do(request)
	if err != nil {
		if requestErr, ok := errors.AsType[*url.Error](err); ok {
			err = requestErr.Err
		}

		return UpstreamProbe{Detail: fmt.Sprintf("%s: %v", label, err)}
	}
	defer func() { _ = response.Body.Close() }()

	return UpstreamProbe{
		OK:     response.StatusCode >= 200 && response.StatusCode < 300,
		Detail: fmt.Sprintf("%s returned HTTP %d via the gateway", label, response.StatusCode),
	}
}
