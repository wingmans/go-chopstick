package charts

import (
	"database/sql"
	"encoding/json"
	"html"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/web/components/chart"
)

func chartMarketFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	path := filepath.Join(root, "market.db")
	if err := prices.Setup(t.Context(), path, filepath.Join(root, "batches")); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	_, err = db.ExecContext(t.Context(), `
		INSERT INTO securities (provider, symbol, cik, name, updated_at)
		VALUES ('yahoo', 'AAPL', '0000320193', 'Apple Inc.', ''),
		       ('yahoo', 'MSFT', '0000789019', 'Microsoft Corporation', ''),
		       ('other', 'AAPL', '0000320193', 'Other Apple series', '');
		INSERT INTO prices (provider, symbol, observation_date, currency, close, adjusted_close, updated_at)
		VALUES ('yahoo', 'AAPL', '2025-02-27', 'USD', 81, 78, ''),
		       ('yahoo', 'AAPL', '2025-02-28', 'USD', 82, 79, ''),
		       ('yahoo', 'AAPL', '2025-03-24', 'USD', 90, 88, ''),
		       ('yahoo', 'AAPL', '2025-03-25', 'USD', 95, 93, ''),
		       ('yahoo', 'AAPL', '2025-03-26', 'USD', 98, 96, ''),
		       ('yahoo', 'AAPL', '2025-03-28', 'USD', 100, 98, ''),
		       ('yahoo', 'AAPL', '2025-03-31', 'USD', 110, 108, ''),
		       ('yahoo', 'MSFT', '2025-03-25', 'USD', 200, 100, ''),
		       ('yahoo', 'MSFT', '2025-03-27', 'USD', 195, 96, ''),
		       ('yahoo', 'MSFT', '2025-03-28', 'USD', 190, 95, ''),
		       ('yahoo', 'MSFT', '2025-03-31', 'USD', 220, 120, ''),
		       ('other', 'AAPL', '2099-01-01', 'USD', 999, 999, '');
		UPDATE prices SET open = 108, high = 112, low = 107, volume = 1000000
		WHERE provider = 'yahoo' AND symbol = 'AAPL' AND observation_date = '2025-03-31';
		UPDATE prices SET volume = 750000
		WHERE provider = 'yahoo' AND symbol = 'MSFT' AND observation_date = '2025-03-31';
		INSERT INTO corporate_actions (provider, symbol, source_id, action_date, action_type, amount, updated_at)
		VALUES ('yahoo', 'AAPL', 'dividend:1', '2025-03-26', 'dividend', 0.25, '');
	`)
	if err != nil {
		t.Fatal(err)
	}

	return root
}

func TestChartsReadStoredDailyPrices(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	search := requestServer(t, server, "/charts?q=miCro")
	requireResponse(t, search, "Microsoft Corporation", `href="/charts?symbol=MSFT"`,
		`rel="stylesheet" href="/assets/css/chopstick.css"`, `rel="stylesheet" href="`+chart.Stylesheet+`"`)

	cases := []struct {
		query string
		start string
		count int
		close float64
	}{
		{"range=5D", "2025-03-24", 5, 110},
		{"range=1M&price=adjusted", "2025-02-28", 6, 108},
		{"range=MAX", "2025-02-27", 7, 110},
	}
	for _, test := range cases {
		t.Run(test.query, func(t *testing.T) {
			recorder := requestServer(t, server, "/charts/plot?symbol=AAPL&"+test.query)
			requireResponse(t, recorder, "2025-03-31", "110.00 USD", "+10.00 (+10.00%)", `data-readout="volume">1,000,000`)

			points := readChartPoints[chart.Price](t, recorder.Body.String())
			if len(points) != test.count || points[0].Date != test.start || points[len(points)-1].Value != test.close {
				t.Fatalf("unexpected stored prices: %v", points)
			}

			latest := points[len(points)-1]
			if points[0].Volume != nil || latest.Volume == nil || *latest.Volume != 1_000_000 {
				t.Fatalf("unexpected line chart volumes: %+v", points)
			}
		})
	}

	candles := requestServer(t, server, "/charts/plot?symbol=AAPL&range=5D&price=candles")
	requireResponse(t, candles)

	bars := readChartPoints[chart.Candle](t, candles.Body.String())
	if len(bars) != 5 || bars[0].High != nil || bars[0].Volume != nil ||
		bars[4].High == nil || *bars[4].High != 112 || bars[4].Volume == nil || *bars[4].Volume != 1_000_000 {
		t.Fatalf("unexpected chart candles: %+v", bars)
	}

	_, events, _ := strings.Cut(candles.Body.String(), "data-chart-events>")
	events, _, _ = strings.Cut(events, "</script>")

	var markers []chart.Event
	if err := json.Unmarshal([]byte(events), &markers); err != nil {
		t.Fatal(err)
	}

	if len(markers) != 1 || markers[0] != (chart.Event{Date: "2025-03-26", Marker: "D", Label: "Dividend 0.25 USD"}) {
		t.Fatalf("unexpected chart markers: %+v", markers)
	}
}

func TestComparisonVolumeFollowsFirstStock(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	for _, basis := range []string{"close", "adjusted"} {
		for _, test := range []struct {
			symbol, compare, label string
			volume                 int64
		}{
			{"AAPL", "MSFT", "1,000,000", 1_000_000},
			{"MSFT", "AAPL", "750,000", 750_000},
		} {
			path := "/charts/plot?range=5D&price=" + basis + "&symbol=" + test.symbol + "&compare=" + test.compare
			response := requestServer(t, server, path)
			requireResponse(t, response, test.symbol+` Volume</dt><dd data-readout="volume">`+test.label)

			points := readChartPoints[chart.ComparisonPoint](t, response.Body.String())
			if len(points) != 3 || points[0].Volume != nil || points[1].Volume != nil ||
				points[2].Volume == nil || *points[2].Volume != test.volume {
				t.Fatalf("%s: unexpected volume on shared dates: %+v", path, points)
			}
		}
	}
}

func TestChartsAlignComparisonAndPrimaryAverage(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	path := "/charts/plot?symbol=AAPL&range=5D&price=adjusted&compare=msft&sma=2"
	comparison := requestServer(t, server, path)
	requireResponse(t, comparison)

	points := readChartPoints[chart.ComparisonPoint](t, comparison.Body.String())

	want := []chart.ComparisonPoint{
		{Date: "2025-03-25", Primary: 100, Reference: 100},
		{Date: "2025-03-28", Primary: 100 * 98.0 / 93, Reference: 95},
		{Date: "2025-03-31", Primary: 100 * 108.0 / 93, Reference: 120},
	}
	if len(points) != len(want) {
		t.Fatalf("comparison dates = %+v, want %+v", points, want)
	}

	for i, point := range points {
		if point.Date != want[i].Date || math.Abs(point.Primary-want[i].Primary) > 1e-9 ||
			math.Abs(point.Reference-want[i].Reference) > 1e-9 {
			t.Fatalf("comparison point = %+v, want %+v", point, want[i])
		}
	}

	averages, _ := readChartAverages(t, comparison.Body.String())
	if len(averages) != 1 || averages[0].Offset != 0 || len(averages[0].Values) != len(points) {
		t.Fatalf("unexpected comparison averages: %+v", averages)
	}

	for i, adjustedAverage := range []float64{90.5, 97, 103} {
		if want := 100 * adjustedAverage / 93; math.Abs(averages[0].Values[i]-want) > 1e-9 {
			t.Errorf("comparison SMA at %s = %v, want %v", points[i].Date, averages[0].Values[i], want)
		}
	}
}

func TestChartsRestoreCandlesAndAveragesAfterComparison(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	lines := requestServer(t, server, "/charts/plot?symbol=AAPL&range=5D&price=close&compare=MSFT&sma=2")
	candlesURL := "/charts/plot?compare=MSFT&price=candles&range=5D&sma=2&symbol=AAPL"
	requireResponse(t, lines, `hx-get="`+html.EscapeString(candlesURL)+`">Candles</a>`)

	comparison := requestServer(t, server, candlesURL)
	adjustedURL := "/charts/plot?compare=MSFT&price=adjusted&range=5D&resume=candles&sma=2&symbol=AAPL"
	requireResponse(t, comparison, `hx-get="`+html.EscapeString(adjustedURL)+`"`,
		`aria-current="true">Candles</span>`, "Full candles for 1 of 3 sessions", "AAPL Open",
		`data-readout="volume">1,000,000`, `data-chart="comparison"`)

	points := readChartPoints[chart.ComparisonPoint](t, comparison.Body.String())
	if len(points) != 3 || points[0].Candle == nil || points[0].Candle.Date != "2025-03-25" ||
		points[0].Candle.Open != nil || points[0].Candle.Close != 95 || points[2].Candle == nil ||
		points[2].Candle.High == nil || *points[2].Candle.High != 112 || points[2].Candle.Close != 110 ||
		math.Abs(points[2].Primary-100*110.0/95) > 1e-9 || math.Abs(points[2].Reference-110) > 1e-9 {
		t.Fatalf("unexpected comparison candles: %+v", points)
	}

	reloaded := requestServer(t, server, comparison.Header().Get("Hx-Replace-Url"))
	requireResponse(t, reloaded, `aria-current="true">Candles</span>`, "AAPL Open", "MSFT")

	adjusted := requestServer(t, server, adjustedURL)
	clearURL := "/charts/plot?price=candles&range=5D&sma=2&symbol=AAPL"
	requireResponse(t, adjusted, `hx-get="`+html.EscapeString(clearURL)+`"`, "Clear comparison")

	restored := requestServer(t, server, clearURL)
	requireResponse(t, restored)

	bars := readChartPoints[chart.Candle](t, restored.Body.String())
	if len(bars) != 5 || bars[4].High == nil || *bars[4].High != 112 {
		t.Fatalf("candles were not restored: %+v", bars)
	}

	averages, _ := readChartAverages(t, restored.Body.String())
	if len(averages) != 1 || len(averages[0].Values) != 5 || averages[0].Values[4] != 105 {
		t.Fatalf("closing-price SMA was not restored: %+v", averages)
	}
}

func TestChartsKeepPlotOnMissingComparison(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	const (
		params     = "?symbol=AAPL&range=5Y&price=candles"
		notice     = "No stored prices for HHH in this range."
		noticeSlot = `id="chart-comparison-notice" role="status">`
	)

	page := requestServer(t, server, "/charts"+params)
	requireResponse(t, page, noticeSlot+"</div>", `data-chart="candles"`)

	missing := requestServer(t, server, "/charts/plot"+params+"&compare=HHH")
	requireResponse(t, missing, "<p>"+notice+"</p>")

	if missing.Header().Get("Hx-Retarget") != "#chart-comparison-notice" ||
		missing.Header().Get("Hx-Replace-Url") != "" || strings.Contains(missing.Body.String(), "<price-chart>") {
		t.Fatalf("missing comparison should only update its notice: headers=%v body=%s", missing.Header(), missing.Body)
	}

	fallback := requestServer(t, server, "/charts"+params+"&compare=HHH")
	requireResponse(t, fallback, noticeSlot+"<p>"+notice+"</p>", `data-chart="candles"`)

	retry := requestServer(t, server, "/charts/plot"+params+"&compare=MSFT")
	requireResponse(t, retry, noticeSlot+"</div>", `data-chart="comparison"`)

	if retry.Header().Get("Hx-Retarget") != "" || !strings.Contains(retry.Header().Get("Hx-Replace-Url"), "compare=MSFT") {
		t.Fatalf("valid retry should replace the plot: headers=%v", retry.Header())
	}
}

func TestChartsAdjustedAveragesUseEarlierCloses(t *testing.T) {
	server := chartRoutes(chartMarketFixture(t))

	path := "/charts/plot?symbol=AAPL&range=5D&price=adjusted&sma=2,3,200"
	response := requestServer(t, server, path)
	requireResponse(t, response)

	averages, data := readChartAverages(t, response.Body.String())

	if len(averages) != 3 || averages[0].Offset != 0 || len(averages[0].Values) != 5 || averages[0].Values[0] != 83.5 ||
		averages[1].Offset != 0 || len(averages[1].Values) != 5 || math.Abs(averages[1].Values[0]-245.0/3) > 1e-9 ||
		averages[2].Period != 200 || len(averages[2].Values) != 0 {
		t.Fatalf("unexpected adjusted averages: %+v", averages)
	}

	reloadURL := response.Header().Get("Hx-Replace-Url")
	if reloadURL == "" {
		t.Fatal("chart fragment did not save the active URL")
	}

	reloaded := requestServer(t, server, reloadURL)
	requireResponse(t, reloaded, `data-chart-averages>`+data+`</script>`)
}

func TestChartsWithNoMarketDatabase(t *testing.T) {
	root := t.TempDir()

	server := chartRoutes(root)
	page := requestServer(t, server, "/charts")
	requireResponse(t, page, "Choose a stock or currency pair.", `href="/charts">Clear</a>`)

	if strings.Contains(page.Body.String(), "data-chart-points") {
		t.Fatal("empty chart displayed data without a selected symbol")
	}

	stock := requestServer(t, server, "/charts?symbol=AAPL")
	requireResponse(t, stock, "Set up the market database")

	if _, err := os.Stat(filepath.Join(root, "market.db")); !os.IsNotExist(err) {
		t.Fatalf("missing market database was touched: %v", err)
	}
}

func readChartAverages(t *testing.T, html string) ([]chart.MovingAverage, string) {
	t.Helper()

	_, data, _ := strings.Cut(html, "data-chart-averages>")
	data, _, _ = strings.Cut(data, "</script>")

	var averages []chart.MovingAverage
	if err := json.Unmarshal([]byte(data), &averages); err != nil {
		t.Fatal(err)
	}

	return averages, data
}

func seedChartRates(t *testing.T, root string) {
	t.Helper()

	path := filepath.Join(root, "forex.db")
	if err := forex.Setup(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	_, err = db.ExecContext(t.Context(), `
		INSERT INTO rates (currency, denomination, observation_date, rate)
		VALUES ('USD', 'EUR', '2026-11-16', 1.20),
		       ('USD', 'EUR', '2026-11-13', 1.10);
	`)
	if err != nil {
		t.Fatal(err)
	}

	var version int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("forex database schema version = %d, error = %v", version, err)
	}
}

func TestChartsReadLocalReferenceRates(t *testing.T) {
	root := t.TempDir()
	seedChartRates(t, root)

	server := chartRoutes(root)
	page := requestServer(t, server, "/charts?symbol=EUR%2FUSD&range=5D")
	requireResponse(t, page, ">Currency</option>", ">Forex</button>", `href="/charts">Clear</a>`)

	fragment := requestServer(t, server, "/charts/plot?symbol=EUR%2FUSD&range=5D")
	requireResponse(t, fragment)

	rates := readChartPoints[chart.Rate](t, fragment.Body.String())
	if len(rates) != 2 || rates[0].Date != "2026-11-13" || rates[1].Value != 1.20 {
		t.Fatalf("unexpected ECB observations: %v", rates)
	}
}

func readChartPoints[T any](t *testing.T, html string) []T {
	t.Helper()

	_, script, _ := strings.Cut(html, "data-chart-points>")
	payload, _, _ := strings.Cut(script, "</script>")

	var data []T
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		t.Fatal(err)
	}

	return data
}

func chartRoutes(root string) *http.ServeMux {
	mux := http.NewServeMux()
	Register(mux, filepath.Join(root, "market.db"), filepath.Join(root, "forex.db"), nil)

	return mux
}

func requestServer(t *testing.T, server http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	record := httptest.NewRecorder()
	server.ServeHTTP(record, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	return record
}

func requireResponse(t *testing.T, record *httptest.ResponseRecorder, markers ...string) {
	t.Helper()

	if record.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", record.Code, record.Body)
	}

	for _, marker := range markers {
		if !strings.Contains(record.Body.String(), marker) {
			t.Errorf("body missing %q: %s", marker, record.Body)
		}
	}
}

func TestCurrencyInventoryNotice(t *testing.T) {
	for _, state := range []string{"absent", "empty", "corrupt", "populated"} {
		t.Run(state, func(t *testing.T) {
			root := chartMarketFixture(t)
			path := filepath.Join(root, "forex.db")

			switch state {
			case "corrupt":
				if err := os.WriteFile(path, []byte("invalid SQLite database"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "empty":
				if err := forex.Setup(t.Context(), path); err != nil {
					t.Fatal(err)
				}
			case "populated":
				seedChartRates(t, root)
			}

			page := requestServer(t, chartRoutes(root), "/charts?symbol=AAPL")
			requireResponse(t, page, "data-chart-points", "AAPL")

			body := page.Body.String()
			if strings.Contains(body, "Could not load currency pairs.") != (state == "corrupt") ||
				strings.Contains(body, "EUR/USD") != (state == "populated") {
				t.Errorf("wrong currency selector or notice for %s database", state)
			}
		})
	}
}
