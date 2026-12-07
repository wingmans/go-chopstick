package register

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"wingman.com/chopstick/internal/platform/appdata"
)

const (
	pilotFile = "../../golden/register.json"
	pilotDate = "2026-12-04"
)

func TestNormalizeCIK(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
		err   error
	}{
		{input: ""},
		{input: " 1652044\t", want: "0001652044"},
		{input: "0001652044", want: "0001652044"},
		{input: " ", err: ErrInput},
		{input: "0000000000", err: ErrInput},
		{input: "00001652044", err: ErrInput},
		{input: "+1652044", err: ErrInput},
	} {
		got, err := normalizeCIK(test.input)
		if got != test.want || !errors.Is(err, test.err) {
			t.Errorf("normalizeCIK(%q) = %q, %v; want %q, %v", test.input, got, err, test.want, test.err)
		}
	}
}

func TestRegisterWritersShareArchiveLock(t *testing.T) {
	store := testRegister(t)
	ctx := t.Context()

	lock, err := appdata.AcquireLock(store.lockPath())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = lock.Close() })

	for _, command := range []struct {
		name string
		run  func() error
	}{
		{"setup", func() error { return store.Setup(ctx) }},
		{"import", func() error { return store.Import(ctx, pilotFile, io.Discard) }},
		{"refresh", func() error { return store.Refresh(ctx, io.Discard) }},
		{"replay", func() error { return store.Replay(ctx, io.Discard) }},
	} {
		t.Run(command.name, func(t *testing.T) {
			if err := command.run(); !errors.Is(err, appdata.ErrLocked) {
				t.Fatalf("command returned %v, want %v", err, appdata.ErrLocked)
			}
		})
	}
}

func TestCuratedPilot(t *testing.T) {
	store := testRegister(t)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := store.Import(t.Context(), pilotFile, io.Discard); err != nil {
			t.Fatal(err)
		}
	}

	snapshot := testSnapshot(t, store, pilotDate)
	if got := snapshot.Coverage(); got != (Coverage{Total: 6, Confirmed: 5, Unresolved: 1}) {
		t.Fatalf("pilot coverage = %+v", got)
	}

	alphabet, err := snapshot.Lookup("", "1652044")
	if err != nil || len(alphabet) != 2 {
		t.Fatalf("Alphabet = %+v, %v", alphabet, err)
	}

	for _, ref := range alphabet {
		if len(ref.Associations) != 1 || ref.Associations[0].LEI != "5493006MHB84DD0ZWV18" {
			t.Fatalf("missing Alphabet LEI in %+v", ref)
		}

		if ref.ISIN == "US02079K3059" && ref.FIGI != "BBG000BQ2C28" {
			t.Fatalf("missing Alphabet FIGI in %+v", ref)
		}
	}

	tsm := lookupOne(t, snapshot, "US8740391003")
	if tsm.Underlying == nil || tsm.Underlying.UnderlyingUnits != 5 ||
		tsm.UnderlyingISIN != "TW0002330008" || tsm.Associations[0].Role != "operating_issuer" {
		t.Fatalf("unexpected ADS mapping: %+v", tsm)
	}

	magnum := lookupOne(t, snapshot, "NL0015002MS2")
	if len(magnum.Listings) != 3 {
		t.Fatalf("Magnum listings = %+v", magnum.Listings)
	}

	beforeListing := lookupOne(t, testSnapshot(t, store, "2025-12-07"), magnum.ISIN)
	if len(beforeListing.Listings) != 0 {
		t.Fatalf("Magnum traded before its listing: %+v", beforeListing.Listings)
	}

	batches, err := store.BatchStatus(t.Context())
	if err != nil || len(batches) != 1 || batches[0].State != "applied" ||
		batches[0].Attempts != 1 || batches[0].Processed != batches[0].Total || batches[0].Total == 0 {
		t.Fatalf("pilot batch status = %+v, %v", batches, err)
	}
}

func TestRefreshAndReplayAfterInterruption(t *testing.T) {
	store := testRegister(t)

	files, err := store.files()
	if err != nil {
		t.Fatal(err)
	}

	first, _, err := store.retain(pilotFile, files)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate interruption after the accepted file is published but before
	// the database transaction commits.
	if err := store.move(first, accepted); err != nil {
		t.Fatal(err)
	}

	correction := writeBatch(t, `{
		"version": 1,
		"closures": [{"record":"listing","id":"googl-xnas","to":"2026-12-07","source":"test correction"}],
		"listings": [
			{"id":"googl-transfer","security_id":"alphabet-a","ticker":"GOOGL","mic":"XNYS",
			 "from":"2026-12-07","source":"test transfer"},
			{"id":"googl-reuse","security_id":"alphabet-c","ticker":"GOOGL","mic":"XNAS",
			 "from":"2026-12-07","source":"test ticker reuse"}
		]
	}`)

	files, err = store.files()
	if err != nil {
		t.Fatal(err)
	}
	// This batch is still pending and depends on the earlier accepted batch.
	if _, _, err := store.retain(correction, files); err != nil {
		t.Fatal(err)
	}

	if err := store.Refresh(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}

	before := lookupOne(t, testSnapshot(t, store, "2026-12-06"), "US02079K3059")
	current := testSnapshot(t, store, "2026-12-07")
	after := lookupOne(t, current, before.ISIN)

	classC := lookupOne(t, current, "US02079K1079")
	if before.Listings[0].MIC != "XNAS" || before.Listings[0].EndSource != "test correction" ||
		len(after.Listings) != 1 || after.Listings[0].MIC != "XNYS" ||
		len(classC.Listings) != 2 || classC.Listings[1].Ticker != "GOOGL" {
		t.Fatalf("ticker history or reuse lost: before=%+v after=%+v class C=%+v", before, after, classC)
	}

	if err := store.Import(t.Context(), pilotFile, io.Discard); err != nil {
		t.Fatal(err)
	}

	if err := store.Replay(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}

	if replayed := testSnapshot(t, store, current.Date); !reflect.DeepEqual(current, replayed) {
		t.Fatal("replay changed the corrected projection")
	}

	// The retained files are enough to restore a newly provisioned database.
	restored := testRegister(t)

	archive, err := os.OpenRoot(restored.raw)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = archive.Close() })

	files, err = store.files()
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		raw, err := os.ReadFile(store.path(file))
		if err != nil {
			t.Fatal(err)
		}

		if err := archive.WriteFile(filepath.Join(file.state, file.name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := restored.Replay(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}

	if replayed := testSnapshot(t, restored, current.Date); !reflect.DeepEqual(current, replayed) {
		t.Fatal("file-only replay changed the corrected projection")
	}
}

func TestRejectConflictingBatchAndPreserveProjection(t *testing.T) {
	store := testRegister(t)
	if err := store.Import(t.Context(), pilotFile, io.Discard); err != nil {
		t.Fatal(err)
	}

	initial := testSnapshot(t, store, pilotDate)

	path := writeBatch(t, `{
		"version": 1,
		"securities": [{"id":"apple","isin":"US0378331005","kind":"common stock",
			"first_seen":"2026-12-04","source":"test security"}],
		"associations": [{"id":"incorrect","security_id":"alphabet-a","entity_id":"alphabet",
			"cik":"111","role":"issuer","status":"confirmed","from":"2026-12-04",
			"verified_on":"2026-12-04","source":"test conflict"}]
	}`)
	if err := store.Import(t.Context(), path, io.Discard); err == nil {
		t.Fatal("conflicting association was accepted")
	}

	batches, err := store.BatchStatus(t.Context())
	if err != nil || len(batches) != 2 || batches[0].State != rejected ||
		batches[0].Processed != 1 || batches[0].Total != 2 ||
		!strings.Contains(batches[0].LastError, "conflicting confirmed association") {
		t.Fatalf("unexpected rejection status: %+v, %v", batches, err)
	}

	if err := store.Import(t.Context(), path, io.Discard); err == nil {
		t.Fatal("byte-for-byte retry of a rejected file succeeded")
	}

	if current := testSnapshot(t, store, pilotDate); !reflect.DeepEqual(initial, current) {
		t.Fatal("failed batch changed the projection")
	}

	files, err := store.files()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(store.path(files[0]), []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.Replay(t.Context(), io.Discard); err == nil {
		t.Fatal("replay accepted a modified file")
	}

	if current := testSnapshot(t, store, pilotDate); !reflect.DeepEqual(initial, current) {
		t.Fatal("failed replay changed the projection")
	}

	if _, err := initial.Lookup("US02079K3050", ""); !errors.Is(err, ErrInput) {
		t.Fatalf("invalid ISIN error = %v", err)
	}
}

func testRegister(t *testing.T) Register {
	t.Helper()

	store := At(t.TempDir())
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	return store
}

func testSnapshot(t *testing.T, store Register, date string) Snapshot {
	t.Helper()

	snapshot, err := store.Snapshot(t.Context(), date)
	if err != nil {
		t.Fatal(err)
	}

	return snapshot
}

func lookupOne(t *testing.T, snapshot Snapshot, isin string) Reference {
	t.Helper()

	result, err := snapshot.Lookup(isin, "")
	if err != nil || len(result) != 1 {
		t.Fatalf("lookup %s = %+v, %v", isin, result, err)
	}

	return result[0]
}

func writeBatch(t *testing.T, data string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "input.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}
