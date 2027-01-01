package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/cmd/internal/viewer"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/process"
	"wingmans/chopstick/internal/testhelper"
	"wingmans/chopstick/internal/web"
	"wingmans/chopstick/internal/web/site"

	appconfig "wingmans/chopstick/internal/config"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	ingestedgar "wingmans/chopstick/internal/ingest/edgar"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestNewsCandidateSeedAndOnDemandDownload(t *testing.T) {
	dir := appdata.Dir(t.TempDir())

	cfg := appconfig.Defaults(dir)
	cfg.NATSURL = testhelper.StartJetStream(t, "../..")

	cfg.CommandAddress, cfg.HTTPAddress = availableAddress(t), availableAddress(t)
	cfg.Interval = time.Hour

	now := time.Now().UTC()
	cfg.FromYear = now.Year()

	const (
		candidate = "0000000900-26-000001"
		second    = "0000000900-26-000003"
		active    = "0000789019-26-000004"
		queued    = "0000789019-26-000005"
	)

	requests := make(chan string, 4)
	release := make(chan struct{})

	var inFlight atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accession := strings.TrimSuffix(filepath.Base(r.URL.Path), ".txt")
		if accession != candidate && accession != second && accession != active && accession != queued {
			http.NotFound(w, r)

			return
		}

		if inFlight.Add(1) != 1 {
			t.Error("filing downloads overlapped")
		}
		defer inFlight.Add(-1)

		select {
		case requests <- accession:
		case <-r.Context().Done():
			return
		}

		if accession == active || accession == queued {
			select {
			case <-release:
			case <-r.Context().Done():
			}

			_, _ = fmt.Fprintln(w, "automatic submission")

			return
		}

		_, _ = fmt.Fprintf(w, "<SEC-DOCUMENT>%s.txt\n<SEC-HEADER>header\n"+
			"ACCESSION NUMBER: %s\nCONFORMED SUBMISSION TYPE: F-1\nCENTRAL INDEX KEY: 0000000900\n"+
			"FILED AS OF DATE: %s\n</SEC-HEADER>\n<DOCUMENT>\n<TYPE>F-1\n<SEQUENCE>1\n"+
			"<FILENAME>prospectus.htm\n<TEXT>\n<html>Example prospectus</html>\n</TEXT>\n</DOCUMENT>\n",
			accession, accession, now.Format("20060102"))
	}))
	t.Cleanup(upstream.Close)
	proxy := outbound.Config{GatewayURL: upstream.URL, Username: "fixture", Password: "fixture"}
	startIngest := func(ctx context.Context, cfg appconfig.Config, logger *slog.Logger) error {
		return runIngest(ctx, cfg.Ingest(), proxy, logger)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.MasterPath), 0o750); err != nil {
		t.Fatal(err)
	}

	index := fmt.Sprintf("900|Outside-set candidate|F-1|%s|edgar/data/900/%s.txt\n"+
		"900|Second candidate|F-1|%s|edgar/data/900/%s.txt\n"+
		"901|Older candidate|10-12B|%s|edgar/data/901/0000000901-26-000002.txt\n",
		now.Format(time.DateOnly), candidate, now.Format(time.DateOnly), second, now.AddDate(0, 0, -90).Format(time.DateOnly))
	if err := os.WriteFile(cfg.MasterPath, []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	for range 2 {
		if err := ingestedgar.ReconcileMasterIndex(ctx, cfg.Ingest().DiscoveryConfig, logger); err != nil {
			t.Fatal(err)
		}
	}

	catalog, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()

	stats, err := catalog.Stats(ctx)
	if err != nil || stats.Accessions != 2 || stats.OutboxPublished != 2 || len(requests) != 0 {
		t.Fatalf("seed stats = %+v, downloads = %d, error = %v", stats, len(requests), err)
	}

	filing, err := catalog.GetFiling(ctx, candidate)
	if err != nil || filing.CIK != "0000000900" || filing.FormType != "F-1" {
		t.Fatalf("seeded filing = %+v, error = %v", filing, err)
	}

	cfg.SetName, cfg.CIKs = "fixture", []string{"0000789019"}
	runTestService(t, ctx, cfg, startIngest)

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	waitForService(t, ctx, "candidate selection", func() bool {
		info, err := bus.JetStream().ConsumerInfo(events.StreamName, events.SelectionDurable)

		return err == nil && info.Delivered.Consumer > 0 && info.NumAckPending == 0
	})

	info, err := bus.JetStream().ConsumerInfo(events.StreamName, events.SubmissionDurable)
	if err != nil || info.NumPending != 0 || info.Delivered.Consumer != 0 || len(requests) != 0 {
		t.Fatalf("candidate was scheduled for automatic download: %+v, requests = %d, error = %v", info, len(requests), err)
	}

	webConfig := web.Defaults(dir)
	webConfig.HTTPAddress, webConfig.CommandAddress = cfg.HTTPAddress, cfg.CommandAddress
	runTestService(t, ctx, webConfig, viewer.Serve)

	url := "http://" + webConfig.HTTPAddress

	waitForService(t, ctx, "candidate News page", func() bool {
		return requestStatus(ctx, http.MethodGet, url+"/news?topic=ipo") == http.StatusOK
	})

	for _, accession := range []string{active, queued} {
		_, err := polling.RecordDiscoveries(ctx, catalog, []events.Event{{
			AccessionNumber: accession, CIK: "0000789019", FormType: "8-K", FilingDate: now.Format(time.DateOnly),
			FilingPath: "edgar/data/789019/" + accession + ".txt", SourceFeed: "ATOM",
		}})
		if err != nil {
			t.Fatal(err)
		}
	}

	if err := polling.PublishPending(ctx, catalog, bus); err != nil {
		t.Fatal(err)
	}

	waitForService(t, ctx, "first automatic download with another waiting", func() bool {
		info, err := bus.JetStream().ConsumerInfo(events.StreamName, events.SubmissionDurable)

		return err == nil && info.NumPending == 1 && len(requests) == 1
	})

	for _, id := range []string{candidate, second} {
		if code := requestStatus(ctx, http.MethodPost, url+"/news/actions/download/"+id); code != http.StatusOK {
			t.Fatalf("queue %s: HTTP %d", id, code)
		}
	}

	select {
	case release <- struct{}{}:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	for _, want := range []string{active, candidate, second, queued} {
		select {
		case got := <-requests:
			if got != want {
				t.Fatalf("next download = %s, want %s", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("waiting for download %s: %v", want, ctx.Err())
		}
	}

	// The second automatic download is still blocked at the gateway.
	if code := requestStatus(ctx, http.MethodGet, url+"/viewer/0000000900/"+candidate+"/"); code != http.StatusOK {
		t.Fatalf("cached viewer: HTTP %d", code)
	}

	close(release)
}

func TestServicesDrainRetainedFilingsAfterIngestStops(t *testing.T) {
	dir := appdata.Dir(t.TempDir())

	cfg := appconfig.Defaults(dir)
	cfg.NATSURL = testhelper.StartJetStream(t, "../..")

	cfg.SetName, cfg.CIKs = "fixture", []string{"0000789019"}
	cfg.CommandAddress, cfg.HTTPAddress = availableAddress(t), availableAddress(t)
	cfg.Interval = time.Hour
	cfg.MaxAttempts = 1

	const (
		financial   = "0001193125-26-191457"
		owner       = "0000000001-26-000001"
		failedOwner = "0000000001-26-000002"
	)

	sample, err := os.ReadFile("../../golden/formtypes/sample_8-K.txt")
	if err != nil {
		t.Fatal(err)
	}

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case financial + ".txt":
			_, _ = w.Write(sample)
		case owner + ".txt":
			_, _ = fmt.Fprintf(w, ownershipSubmission, owner, owner)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(gateway.Close)
	proxy := outbound.Config{GatewayURL: gateway.URL, Username: "user", Password: "pass"}
	startIngest := func(ctx context.Context, cfg appconfig.Config, logger *slog.Logger) error {
		return runIngest(ctx, cfg.Ingest(), proxy, logger)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.MasterPath), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(cfg.MasterPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	catalog, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()

	stopIngest := runTestService(t, ctx, cfg, startIngest)

	fixtures := []events.Event{
		{AccessionNumber: financial, CIK: "0000789019", FormType: "8-K", FilingDate: "2026-04-29"},
		{AccessionNumber: owner, CIK: "0000000100", FormType: "4", FilingDate: "2026-02-15"},
		{AccessionNumber: failedOwner, CIK: "0000000100", FormType: "4", FilingDate: "2026-02-15"},
	}
	for index := range fixtures {
		event := &fixtures[index]
		event.EventID = "filing.discovered:" + event.AccessionNumber
		event.FilingPath = "edgar/data/" + strings.TrimLeft(event.CIK, "0") + "/" + event.AccessionNumber + ".txt"
		event.SourceFeed = "ATOM"
	}

	if _, err := polling.RecordDiscoveries(ctx, catalog, fixtures); err != nil {
		t.Fatal(err)
	}

	if err := polling.PublishPending(ctx, catalog, bus); err != nil {
		t.Fatal(err)
	}

	waitForService(t, ctx, "acquisition backlog", func() bool {
		financialWork, err := bus.JetStream().ConsumerInfo(events.StreamName, events.ExtractionDurable)
		if err != nil || financialWork.NumPending != 1 {
			return false
		}

		ownershipWork, err := bus.JetStream().ConsumerInfo(events.StreamName, events.OwnershipProcessDurable)

		if err != nil || ownershipWork.NumPending != 1 {
			return false
		}

		failures, err := catalog.WorkFailures(ctx, "download")

		return err == nil && len(failures) == 1 && failures[0].AccessionNumber == failedOwner
	})

	for _, event := range fixtures[:2] {
		path, err := sec.LocalFilingPath(cfg.FilingsDirectory, event.FilingPath)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}

	stopIngest()
	gateway.Close()

	if _, err := os.Stat(filepath.Join(cfg.FilingsDirectory, failedOwner+".txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed download left a final file: %v", err)
	}

	webConfig := web.Defaults(dir)
	webConfig.HTTPAddress = cfg.HTTPAddress
	webConfig.CommandAddress = cfg.CommandAddress

	stopWeb := runTestService(t, ctx, webConfig, viewer.Serve)

	url := "http://" + webConfig.HTTPAddress

	waitForService(t, ctx, "web news page", func() bool {
		return requestStatus(ctx, http.MethodGet, url+"/news") == http.StatusOK
	})

	if status := requestStatus(ctx, http.MethodGet, url+"/viewer/"+fixtures[0].CIK+"/"+financial+"/"); status != http.StatusOK {
		t.Fatalf("open cached filing before processing: status=%d", status)
	}

	stopWeb()

	stopProcess := runTestService(t, ctx, cfg.Processing(), runProcess)

	analysis, err := filingstore.OpenReadOnly(ctx, cfg.AnalysisDB)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = analysis.Close() }()

	ownership, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ownership.Close() }()

	waitForService(t, ctx, "financial and ownership imports", func() bool {
		if _, err := analysis.LoadFilingView(ctx, fixtures[0].CIK, financial); err != nil {
			return false
		}

		completed, err := ownership.Status(ctx, owner)

		return err == nil && completed.Status == "processed"
	})
	stopProcess()

	runTestService(t, ctx, webConfig, viewer.Serve)
	waitForService(t, ctx, "web after processing", func() bool {
		return requestStatus(ctx, http.MethodGet, url+"/news") == http.StatusOK
	})

	action := url + "/news/actions/download/" + financial
	if status := requestStatus(ctx, http.MethodPost, action); status != http.StatusServiceUnavailable {
		t.Fatalf("request download with ingest stopped: status=%d", status)
	}

	restartIngest := runTestService(t, ctx, cfg, startIngest)
	defer restartIngest()

	waitForService(t, ctx, "on-demand download through ingest", func() bool {
		return requestStatus(ctx, http.MethodPost, action) == http.StatusOK
	})
}

func availableAddress(t *testing.T) string {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = listener.Close() }()

	return listener.Addr().String()
}

func runTestService[T any](t *testing.T, parent context.Context, cfg T,
	run func(context.Context, T, *slog.Logger) error,
) func() {
	t.Helper()

	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})

	var err error

	go func() {
		defer close(done)

		err = run(ctx, cfg, slog.New(slog.DiscardHandler))
	}()

	stop := func() {
		cancel()

		select {
		case <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("service exit: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Errorf("service %T did not stop", cfg)
		}
	}
	t.Cleanup(stop)

	return stop
}

func waitForService(t *testing.T, ctx context.Context, operation string, ready func() bool) {
	t.Helper()

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	for !ready() {
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", operation, ctx.Err())
		case <-ticker.C:
		}
	}
}

func requestStatus(ctx context.Context, method, url string) int {
	request, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return 0
	}

	// Each probe closes its connection so web shutdown can finish promptly.
	request.Close = true

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0
	}
	defer func() { _ = response.Body.Close() }()

	return response.StatusCode
}

const ownershipSubmission = `<SEC-DOCUMENT>%s.txt
<SEC-HEADER>header
ACCESSION NUMBER: %s
CONFORMED SUBMISSION TYPE: 4
CENTRAL INDEX KEY: 0000000100
FILED AS OF DATE: 20260215
CONFORMED PERIOD OF REPORT: 20260210
PUBLIC DOCUMENT COUNT: 1
</SEC-HEADER>
<DOCUMENT>
<TYPE>4
<SEQUENCE>1
<FILENAME>form4.xml
<TEXT>
<XML>
<ownershipDocument>
<documentType>4</documentType>
<periodOfReport>2026-02-10</periodOfReport>
<issuer><issuerCik>0000000100</issuerCik><issuerName>Example Inc</issuerName>
<issuerTradingSymbol>EXM</issuerTradingSymbol></issuer>
<reportingOwner><reportingOwnerId><rptOwnerCik>0000000200</rptOwnerCik>
<rptOwnerName>Owner One</rptOwnerName></reportingOwnerId>
<reportingOwnerRelationship><isDirector>1</isDirector></reportingOwnerRelationship>
</reportingOwner>
</ownershipDocument>
</XML>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`

func extractionQueue(t *testing.T) (appconfig.Config, *events.NATS, *pollingstore.Store) {
	t.Helper()

	ctx := t.Context()
	cfg := appconfig.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = testhelper.StartJetStream(t, "../..")

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(bus.CloseImmediately)

	catalog, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = catalog.Close() })

	return cfg, bus, catalog
}

func TestExtractionRecordsWrongAccessionAsFailure(t *testing.T) {
	ctx := t.Context()
	cfg, bus, catalog := extractionQueue(t)
	cfg.MaxAttempts = 1

	const selected = "0001193125-26-191458"

	body, err := os.ReadFile("../../golden/formtypes/sample_8-K.txt")
	if err != nil {
		t.Fatal(err)
	}

	files, err := os.OpenRoot(cfg.FilingsDirectory)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = files.Close() }()

	if err := files.WriteFile(selected+".txt", body, 0o600); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(events.Event{
		AccessionNumber: selected, FormType: "8-K", FilingDate: "2026-04-29",
		FilingPath: "edgar/data/789019/" + selected + ".txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := bus.Publish(ctx, events.SubjectFor(events.DownloadedSubject, "8-K"), selected, payload); err != nil {
		t.Fatal(err)
	}

	if err := process.DrainExtraction(ctx, bus, cfg.Processing(), catalog, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}

	failures, err := catalog.WorkFailures(ctx, "process")
	if err != nil || len(failures) != 1 || failures[0].AccessionNumber != selected ||
		!strings.Contains(failures[0].LastError, "0001193125-26-191457") {
		t.Fatalf("wrong filing was not recorded as failed: %+v, %v", failures, err)
	}
}

func TestExtractionDrainsPastDefectsAndKeepsReviewAfterRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	cfg, bus, catalog := extractionQueue(t)
	cfg.MaxAttempts = 3

	const (
		broken  = "0000000123-25-000001"
		missing = "0000000123-25-000002"
		good    = "0000000123-25-000003"
	)

	publish := func(accession, id string) {
		t.Helper()

		payload, err := json.Marshal(events.Event{
			AccessionNumber: accession, FormType: "10-K", FilingDate: "2025-01-31",
			FilingPath: "edgar/data/123/" + accession + ".txt",
		})
		if err != nil {
			t.Fatal(err)
		}

		if err := bus.Publish(ctx, events.SubjectFor(events.DownloadedSubject, "10-K"), id, payload); err != nil {
			t.Fatal(err)
		}
	}

	write := func(accession, xml string) {
		t.Helper()

		text := "<SEC-DOCUMENT>" + accession + ".txt\n<SEC-HEADER>\nACCESSION NUMBER: " + accession +
			"\nCONFORMED SUBMISSION TYPE: 10-K\nCENTRAL INDEX KEY: 0000000123\nFILED AS OF DATE: 20250131\n" +
			"CONFORMED PERIOD OF REPORT: 20241231\n</SEC-HEADER>\n<DOCUMENT>\n<TYPE>XML\n<SEQUENCE>1\n" +
			"<FILENAME>test_htm.xml\n<TEXT>\n<XML>\n" + xml + "\n</XML>\n</TEXT>\n</DOCUMENT>\n</SEC-DOCUMENT>\n"
		if err := os.WriteFile(filepath.Join(cfg.FilingsDirectory, accession+".txt"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	const root = `<xbrl xmlns="http://www.xbrl.org/2003/instance">`

	write(broken, root)
	write(good, root+"</xbrl>")

	for _, accession := range []string{broken, missing, good} {
		publish(accession, accession)
	}

	drain := func() string {
		t.Helper()

		if err := process.DrainExtraction(ctx, bus, cfg.Processing(), catalog, slog.New(slog.DiscardHandler)); err != nil {
			t.Fatal(err)
		}

		server, err := site.Open(ctx, site.Config{AnalysisDB: cfg.AnalysisDB}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = server.Close() }()

		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodGet, "/filings?review=1", nil))

		if response.Code != http.StatusOK {
			t.Fatalf("review status %d", response.Code)
		}

		return response.Body.String()
	}

	if list := drain(); !strings.Contains(list, broken) || strings.Contains(list, good) {
		t.Error("review list must include only the defective filing after acknowledgement")
	}

	failures, err := catalog.WorkFailures(ctx, "process")
	if err != nil || len(failures) != 1 || failures[0].AccessionNumber != missing ||
		failures[0].Attempts != 1 ||
		!strings.Contains(failures[0].LastError, "extraction blocked for "+missing) {
		t.Errorf("expected only a missing-source failure: %+v, %v", failures, err)
	}

	db, err := filingstore.OpenReadOnly(ctx, cfg.AnalysisDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.LoadFilingView(ctx, "123", good); err != nil {
		t.Fatalf("unrelated filing: %v", err)
	}

	publish(broken, "reuse")

	if !strings.Contains(drain(), broken) {
		t.Error("reuse cleared the outstanding defect")
	}

	write(broken, root+"</xbrl>")
	write(missing, root+"</xbrl>")
	publish(broken, "repaired")

	if n, err := polling.RetryWorkFailures(ctx, catalog, "process", bus); err != nil || n != 1 {
		t.Fatalf("manual retry: %d, %v", n, err)
	}

	if list := drain(); strings.Contains(list, broken) || strings.Contains(list, missing) {
		t.Error("clean replay left a review open")
	}

	if view, err := db.LoadFilingView(ctx, "123", broken); err != nil || view.Counts.Status != "complete" {
		t.Fatalf("repaired filing status: %s, %v", view.Counts.Status, err)
	}

	if failures, err := catalog.WorkFailures(ctx, "process"); err != nil || len(failures) != 0 {
		t.Fatalf("failures after recovery: %+v, %v", failures, err)
	}
}
