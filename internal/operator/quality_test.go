package operator

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
)

func TestOwnershipQualityEvidence(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dir := t.TempDir()
	path := filepath.Join(dir, "ownership.db")

	db, err := store.Initialize(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	const accession = "0001536411-26-000006"

	source, err := os.ReadFile(filepath.Join("..", "web", "site", "testdata", "duquesne", accession+".txt"))
	if err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(dir, "cache")

	file := filepath.Join(cache, accession+".txt")
	if err := os.CopyFS(cache, os.DirFS(filepath.Join("..", "web", "site", "testdata", "duquesne"))); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		filing, err := ownership.Parse(ctx, file)
		if err != nil {
			t.Fatal(err)
		}

		if err := db.Save(ctx, filing); err != nil {
			t.Fatal(err)
		}
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(file)
	if err != nil || sha256.Sum256(after) != sha256.Sum256(source) {
		t.Fatal("cached filing changed")
	}

	reader, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = reader.Close() })

	var out bytes.Buffer

	opt := QualityOptions{CIK: "1536411", Quarter: "2026-06-30", Issue: "value"}
	if err := OwnershipQuality(ctx, reader, &out, opt); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"difference -4", accession + "-index.htm", "20260814155557", "withheld", "95 parsed"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %s: %s", want, out.String())
		}
	}

	out.Reset()

	opt.CSV, opt.Verbose = true, true
	if err := OwnershipQuality(ctx, reader, &out, opt); err != nil {
		t.Fatal(err)
	}

	records, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(records) < 2 {
		t.Fatalf("CSV: %d lines, %v", len(records), err)
	}

	for name, want := range map[string]string{
		"cik": "0001536411", "difference": "-4", "filed_value": "5210860", "row_sum": "5210856", "sources": accession,
	} {
		i := slices.Index(records[0], name)
		if i < 0 || records[1][i] != want {
			t.Fatalf("field %s: %v", name, records[1])
		}
	}

	out.Reset()

	opt.Issue = "scale"
	if err := OwnershipQuality(ctx, reader, &out, opt); err != nil || strings.Contains(out.String(), accession) {
		t.Fatalf("filter: %s, %v", out.String(), err)
	}
}
