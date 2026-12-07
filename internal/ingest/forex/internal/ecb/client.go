package ecb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"wingman.com/chopstick/internal/platform/xerr"
)

const (
	dataset = "EXR"

	// RequestTimeout is the fixed timeout for ECB requests.
	RequestTimeout = 30 * time.Second

	defaultBaseURL       = "https://data-api.ecb.europa.eu"
	defaultSeriesPattern = "D.%s.%s.SP00.A"
)

// Request identifies the ECB series and date bounds to retrieve.
type Request struct {
	Currency      string
	CurrencyDenom string
	StartPeriod   string
	EndPeriod     string
}

type upstreamError struct {
	Code    int
	Status  string
	Message string
}

func (e *upstreamError) Error() string {
	return fmt.Sprintf("unexpected HTTP status %s: %s", e.Status, e.Message)
}

func buildRequestURL(cfg Request) string {
	query := url.Values{}
	if cfg.StartPeriod != "" {
		query.Set("startPeriod", cfg.StartPeriod)
	}

	if cfg.EndPeriod != "" {
		query.Set("endPeriod", cfg.EndPeriod)
	}

	requestURL := fmt.Sprintf(
		"%s/service/data/%s/%s",
		defaultBaseURL,
		url.PathEscape(dataset),
		url.PathEscape(fmt.Sprintf(defaultSeriesPattern, cfg.Currency, cfg.CurrencyDenom)),
	)

	if encoded := query.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}

	return requestURL
}

func fetchXML(ctx context.Context, client *http.Client, requestURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("request creation failed: %w", err)
	}

	req.Header.Set("Accept", "application/xml")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		message := strings.TrimSpace(string(body))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}

		upstreamErr := &upstreamError{Code: resp.StatusCode, Status: resp.Status, Message: message}
		if closeErr := resp.Body.Close(); closeErr != nil {
			return nil, errors.Join(upstreamErr, fmt.Errorf("response body close failed: %w", closeErr))
		}

		return nil, upstreamErr
	}

	body, readErr := io.ReadAll(resp.Body)

	if closeErr := resp.Body.Close(); closeErr != nil {
		return nil, errors.Join(readErr, fmt.Errorf("response body close failed: %w", closeErr))
	}

	return body, readErr
}

// Observation is one published daily rate for the requested pair.
type Observation struct {
	Date  string
	Value float64
}

// FetchXML retrieves the ECB response for a daily series. A 404 or an empty
// response means no data.
func FetchXML(ctx context.Context, client *http.Client, cfg Request) ([]byte, error) {
	body, err := fetchXML(ctx, client, buildRequestURL(cfg))
	if err != nil {
		if upstream, ok := errors.AsType[*upstreamError](err); ok && upstream.Code == http.StatusNotFound {
			return nil, nil
		}

		return nil, classifyFetchError(ctx, cfg, err)
	}

	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}

	return body, nil
}

// ParseObservations validates the daily series and the requested date bounds.
func ParseObservations(source io.Reader, cfg Request) ([]Observation, error) {
	parsed, err := parseGenericData(source)
	if err != nil {
		return nil, err
	}

	if len(parsed.DataSet.Series) == 0 {
		return nil, nil
	}

	series := parsed.DataSet.Series[0]

	key := seriesKeyMap(series)
	if len(parsed.DataSet.Series) != 1 || key["FREQ"] != "D" || key["CURRENCY"] != cfg.Currency ||
		key["CURRENCY_DENOM"] != cfg.CurrencyDenom || key["EXR_TYPE"] != "SP00" || key["EXR_SUFFIX"] != "A" {
		return nil, fmt.Errorf("ECB returned an unexpected series for %s/%s", cfg.Currency, cfg.CurrencyDenom)
	}

	observations := make([]Observation, 0, len(series.Obs))

	seen := make(map[string]struct{}, len(series.Obs))
	for _, item := range series.Obs {
		date := strings.TrimSpace(observationTime(item))
		if _, err := time.Parse(time.DateOnly, date); err != nil || date < cfg.StartPeriod || date > cfg.EndPeriod {
			return nil, fmt.Errorf("ECB observation date %q is outside the requested range or invalid", date)
		}

		if _, exists := seen[date]; exists {
			return nil, fmt.Errorf("duplicate ECB observation for %s", date)
		}

		seen[date] = struct{}{}
		observations = append(observations, Observation{Date: date, Value: item.Value})
	}

	return observations, nil
}

// FetchAndWrite fetches ECB data and writes it in the selected format.
func FetchAndWrite(ctx context.Context, client *http.Client, cfg Request, format string, stdout io.Writer) error {
	data, err := fetchXML(ctx, client, buildRequestURL(cfg))
	if err != nil {
		return classifyFetchError(ctx, cfg, err)
	}

	parsed, err := parseGenericData(bytes.NewReader(data))
	if err != nil {
		return classifyFetchError(ctx, cfg, err)
	}

	if err := parsed.writeOutput(stdout, dataset, format); err != nil {
		return xerr.Wrap(xerr.Internal, "OUTPUT_FAILED", "failed to write output", err)
	}

	return nil
}

func classifyFetchError(ctx context.Context, cfg Request, err error) error {
	details := map[string]any{
		"dataset":        dataset,
		"currency":       cfg.Currency,
		"currency_denom": cfg.CurrencyDenom,
	}

	var upstreamErr *upstreamError

	switch {
	case errors.As(err, &upstreamErr):
		details["status"] = upstreamErr.Status

		return xerr.Wrap(
			xerr.Unavailable,
			"ECB_UNAVAILABLE",
			"ECB service returned an error",
			err,
		).WithDetails(details)
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
		return xerr.Wrap(
			xerr.DeadlineExceeded,
			"ECB_REQUEST_TIMEOUT",
			"ECB request timed out",
			err,
		).WithDetails(details)
	case errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled):
		return xerr.Wrap(
			xerr.Canceled,
			"ECB_REQUEST_CANCELED",
			"ECB request was canceled",
			err,
		).WithDetails(details)
	case isNetworkError(err):
		return xerr.Wrap(
			xerr.Unavailable,
			"ECB_UNAVAILABLE",
			"ECB service is unavailable",
			err,
		).WithDetails(details)
	default:
		return xerr.Wrap(
			xerr.Internal,
			"ECB_FETCH_FAILED",
			"failed to fetch ECB data",
			err,
		).WithDetails(details)
	}
}

func isNetworkError(err error) bool {
	var netErr net.Error

	return errors.As(err, &netErr)
}
