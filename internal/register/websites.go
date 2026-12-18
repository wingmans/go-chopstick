package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"

	"golang.org/x/net/html"
)

// SaveFilingProfile records the profile facts separately from SEC submissions
// snapshots, so filings can be processed before the next snapshot arrives.
func (r Register) SaveFilingProfile(ctx context.Context, source string, meta parser.FilingMetadata, filing *parser.ParsedFiling) error {
	if r.Database == "" || !isProfileFiling(meta.FormType) {
		return nil
	}

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	return saveFilingProfile(ctx, db, source, meta, filing)
}

func isProfileFiling(form string) bool {
	switch strings.TrimSuffix(form, "/A") {
	case "8-K", "10-K", "20-F", "40-F":
		return true
	default:
		return false
	}
}

func (r Register) reprocessFilings(ctx context.Context, cache string, output io.Writer) error {
	entries, err := os.ReadDir(cache)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(output, "No retained filing submissions.")

		return nil
	}

	if err != nil {
		return err
	}

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	var (
		replayed, failed int
		calendarWork     []calendarFiling
	)

	calendarForms := calendar.Forms()

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}

		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".txt" {
			continue
		}

		path := filepath.Join(cache, entry.Name())

		meta, err := parser.ReadSubmissionMetadata(ctx, path)
		if err == nil {
			if slices.Contains(calendarForms, meta.FormType) {
				if filing, ok := cachedCalendarSubmission(meta, entry.Name()); ok {
					calendarWork = append(calendarWork, filing)
				}
			}

			if !isProfileFiling(meta.FormType) {
				continue
			}

			err = saveFilingProfile(ctx, db, path, meta, nil)
		}

		if err != nil {
			failed++

			fmt.Fprintf(output, "%s: %v\n", entry.Name(), err)

			continue
		}

		replayed++
	}

	fmt.Fprintf(output, "Register filing profiles: replayed %d filings, %d failed.\n", replayed, failed)

	if failed > 0 {
		return fmt.Errorf("register filing profile replay failed for %d filings", failed)
	}

	if len(calendarWork) == 0 {
		return nil
	}

	return runCalendarFilings(ctx, db, dbgen.New(db), cache, calendarWork, nil, false, output)
}

func saveFilingProfile(ctx context.Context, db *sql.DB, source string, meta parser.FilingMetadata, filing *parser.ParsedFiling) error {
	filed, err := time.Parse("20060102", meta.FilingDate)
	if err != nil {
		return fmt.Errorf("read filing profile date: %w", err)
	}

	params := dbgen.UpsertFilingProfileParams{CIK: meta.CIK, Accession: meta.Accession, FiledOn: filed.Format(time.DateOnly)}
	if strings.TrimSuffix(meta.FormType, "/A") != "8-K" {
		website, ir, err := filingWebsites(ctx, source, meta.FormType, filing)
		if err != nil {
			return err
		}

		params.Website, params.IRWebsite = submissionText(website), submissionText(ir)

		return dbgen.New(db).UpsertFilingProfile(ctx, params)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)

	for _, filer := range meta.Filers {
		params.CIK, err = normalizeCIK(filer.CIK)
		if err != nil {
			return err
		}

		if params.CIK == "" {
			continue
		}

		params.FiscalYearEnd = submissionText(disclosedFiscalYearEnd(filer.Header))
		if err := queries.UpsertFilingProfile(ctx, params); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func disclosedFiscalYearEnd(header []string) string {
	for _, line := range header {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "FISCAL YEAR END:")
		if !ok {
			continue
		}

		if date := normalizeFiscalYearEnd(value); date != "" {
			return date
		}
	}

	return ""
}

func normalizeFiscalYearEnd(value string) string {
	date, err := time.Parse("0102", strings.TrimSpace(value))
	if err != nil {
		return ""
	}

	return date.Format("01-02")
}

func filingWebsites(ctx context.Context, path, form string, filing *parser.ParsedFiling) (string, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = file.Close() }()

	if filing == nil {
		info, err := file.Stat()
		if err != nil {
			return "", "", err
		}

		filing, err = parser.ReadSubmissionInventory(ctx, parser.SubmissionSource{Name: path, Size: info.Size(), Reader: file})
		if err != nil {
			return "", "", err
		}
	}

	for _, doc := range filing.Documents {
		if doc.Type == form || doc.Type == strings.TrimSuffix(form, "/A") {
			return extractWebsiteURLs(io.NewSectionReader(file, doc.ContentOffset, doc.ContentLength))
		}
	}

	return "", "", nil
}

const disclosedURL = `\b(?:\s|[:,(“"])*(?:is\s+)?(?:(?:located\s+)?at\s+)?(?:\s|[:,(“"])*` +
	`((?:https?://)?(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,63}(?:/[^\s<>"“”]*)?)`

var (
	corporateWebsite = regexp.MustCompile(`(?i)\b(?:(?:our|its corporate|(?:the )?(?:company|registrant|corporation|firm)['’]s)\s+` +
		`(?:(?:main|corporate|company|U\.S\.)\s+)*(?:web\s*site(?:\s+address)?|internet\s+(?:address|site|website))` +
		`|(?:the company maintains|we maintain)\s+a\s+website)` + disclosedURL)
	investorWebsite = regexp.MustCompile(`(?i)\binvestor\s+relations\s+(?:web\s*site|site|page` +
		`|(?:section|portion)\s+of\s+(?:our|its)\s+website)` + disclosedURL)
)

func extractWebsiteURLs(source io.Reader) (string, string, error) {
	tokens := html.NewTokenizer(source)

	var text strings.Builder

	skip := ""

	for {
		switch tokens.Next() {
		case html.ErrorToken:
			if !errors.Is(tokens.Err(), io.EOF) {
				return "", "", tokens.Err()
			}

			prose := strings.Join(strings.Fields(text.String()), " ")

			ir := labeledURL(prose, investorWebsite, false)
			website := labeledURL(prose, corporateWebsite, true)

			if website == ir {
				website = ""
			}

			return website, ir, nil
		case html.CommentToken, html.DoctypeToken:
			continue
		case html.TextToken:
			if skip == "" {
				text.Write(tokens.Text())
			}
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			tag, _ := tokens.TagName()
			name := string(tag)

			if skip != "" {
				if name == skip && tokens.Token().Type == html.EndTagToken {
					skip = ""
				}

				continue
			}

			switch name {
			case "script", "style", "ix:hidden":
				if tokens.Token().Type == html.StartTagToken {
					skip = name
				}
			case "p", "div", "br", "li", "td", "tr":
				text.WriteByte(' ')
			}
		}
	}
}

func labeledURL(prose string, pattern *regexp.Regexp, homepage bool) string {
	for _, match := range pattern.FindAllStringSubmatch(prose, -1) {
		value := strings.TrimRight(match[1], ".,;:!?)”]")
		if !strings.Contains(value, "://") {
			value = "https://" + value
		}

		link, err := url.Parse(value)
		if err != nil || (homepage && link.Path != "" && link.Path != "/") {
			continue
		}

		host := strings.ToLower(link.Hostname())
		if host != "sec.gov" && !strings.HasSuffix(host, ".sec.gov") {
			return link.String()
		}
	}

	return ""
}
