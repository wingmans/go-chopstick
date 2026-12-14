// Package calendar extracts dated corporate disclosures from SEC submissions.
package calendar

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/parser"

	"golang.org/x/net/html"
)

const ParserVersion = "2"

const (
	EarningsRelease    = "earnings_release"
	EarningsCall       = "earnings_call"
	ShareholderMeeting = "shareholder_meeting"
	CashDividend       = "cash_dividend"
	IPO                = "ipo"
	Spinoff            = "spin_off"
	StockSplit         = "stock_split"
	Merger             = "merger"
)

type EventType struct{ Kind, Label string }

func EventTypes() []EventType {
	return []EventType{
		{EarningsRelease, "Earnings release"},
		{EarningsCall, "Earnings call"},
		{ShareholderMeeting, "Shareholder meeting"},
		{CashDividend, "Cash dividend"},
		{IPO, "IPO"},
		{Spinoff, "Spin-off"},
		{StockSplit, "Stock split"},
		{Merger, "Merger"},
	}
}

func Forms() []string {
	return []string{
		"8-K", "8-K/A", "10-K", "10-K/A", "10-Q", "10-Q/A", "6-K", "6-K/A",
		"20-F", "20-F/A", "40-F", "40-F/A", "DEF 14A",
		"S-1", "S-1/A", "F-1", "F-1/A", "424B4", "10-12B", "10-12B/A",
		"20FR12B", "20FR12B/A", "S-4", "S-4/A", "F-4", "F-4/A", "DEFM14A",
	}
}

type Company struct {
	CIK  string `json:"cik"`
	Name string `json:"name"`
}

type Participant struct {
	Company

	Role string `json:"role"`
}

type Observation struct {
	Kind, Anchor, Milestone, Status      string
	Date, Time, Zone, Exchange           string
	DocumentSequence, Document, Evidence string
	Terms                                map[string]string
	Participants                         []Participant
	Subject                              Company
	Revision                             bool
	RequiresContext                      bool
}

type Extraction struct {
	Accession, Form, SHA256 string
	Observations            []Observation
}

type Extractor struct{ rules []eventRule }

func NewExtractor() Extractor { return Extractor{rules: newRules()} }

// Extract inventories an existing complete filing and reads only relevant documents.
func (e Extractor) Extract(ctx context.Context, path string, filer Company, companies []Company) (Extraction, error) {
	file, err := os.Open(path)
	if err != nil {
		return Extraction{}, err
	}
	defer func() { _ = file.Close() }()

	stat, err := file.Stat()
	if err != nil {
		return Extraction{}, err
	}

	inventory, err := parser.ReadSubmissionInventory(ctx, parser.SubmissionSource{
		Name: path, Size: stat.Size(), Reader: file,
	})
	if err != nil {
		return Extraction{}, err
	}

	result := Extraction{
		Accession: inventory.Metadata.Accession,
		Form:      inventory.Metadata.FormType,
		SHA256:    inventory.SourceSHA256,
	}
	form := strings.TrimSuffix(strings.ToUpper(result.Form), "/A")

	for _, doc := range inventory.Documents {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if !calendarDocument(form, doc) {
			continue
		}

		blocks, err := documentBlocks(io.NewSectionReader(file, doc.ContentOffset, doc.ContentLength))
		if err != nil {
			return result, fmt.Errorf("read %s: %w", doc.Filename, err)
		}

		for _, obs := range e.extractDocument(form, doc, blocks, filer, companies) {
			obs.Revision = obs.Revision || strings.HasSuffix(result.Form, "/A")
			result.Observations = append(result.Observations, obs)
		}
	}

	after, err := file.Stat()
	if err != nil {
		return Extraction{}, err
	}

	if after.Size() != stat.Size() || !after.ModTime().Equal(stat.ModTime()) {
		return Extraction{}, errors.New("submission changed during extraction")
	}

	return result, nil
}

func calendarDocument(form string, doc parser.SubmissionDocument) bool {
	ext := strings.ToLower(filepath.Ext(doc.Filename))
	if !slices.Contains([]string{"", ".htm", ".html", ".txt"}, ext) || doc.ContentLength <= 0 {
		return false
	}

	kind := strings.ToUpper(doc.Type)

	return kind == form || kind == form+"/A" || strings.HasPrefix(kind, "EX-99") ||
		strings.HasPrefix(kind, "EX-2.")
}

var sentences = regexp.MustCompile(`[.!?]\s+[A-Z][a-z]+[ \t]`)

func appendSentences(blocks []string, value string) []string {
	start := 0

	for _, split := range sentences.FindAllStringIndex(value, -1) {
		end := split[0] + 1
		prefix := strings.ToLower(value[max(0, end-6):end])

		if slices.ContainsFunc([]string{"a.m.", "p.m.", " inc.", " corp.", " co.", " n.v."},
			func(suffix string) bool { return strings.HasSuffix(prefix, suffix) }) {
			continue
		}

		blocks = append(blocks, strings.TrimSpace(value[start:end]))
		start = end
	}

	return append(blocks, strings.TrimSpace(value[start:]))
}

func documentBlocks(source io.Reader) ([]string, error) {
	reader := bufio.NewReader(source)
	tokenizer := html.NewTokenizer(reader)

	var (
		blocks []string
		block  strings.Builder
	)

	skip := ""
	inRow := false

	flush := func() {
		value := strings.Join(strings.Fields(block.String()), " ")
		block.Reset()

		if value == "" {
			return
		}
		// Split prose blocks while retaining dates and SEC section numbers.
		blocks = appendSentences(blocks, value)
	}

	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			flush()

			if errors.Is(tokenizer.Err(), io.EOF) {
				return blocks, nil
			}

			return nil, tokenizer.Err()
		case html.CommentToken, html.DoctypeToken:
			continue
		case html.TextToken:
			if skip == "" {
				block.Write(tokenizer.Text())
			}
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			tag, _ := tokenizer.TagName()

			name := string(tag)
			if skip != "" {
				if name == skip && tokenizer.Token().Type == html.EndTagToken {
					skip = ""
				}

				continue
			}

			switch name {
			case "script", "style", "ix:hidden":
				if tokenizer.Token().Type == html.StartTagToken {
					skip = name
				}
			case "tr":
				flush()

				inRow = tokenizer.Token().Type == html.StartTagToken
			case "td", "th":
				block.WriteByte(' ')
			case "p", "div", "li", "br", "h1", "h2", "h3":
				if inRow {
					block.WriteByte(' ')
				} else {
					flush()
				}
			}
		}
	}
}

const (
	month = `(?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|` +
		`Sep(?:t(?:ember)?)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)`
	dateText = `(?:` + month + `\s+\d{1,2}(?:st|nd|rd|th)?,?\s+\d{4}|\d{1,2}(?:st|nd|rd|th)?\s+` + month + `\s+\d{4}|\d{4}-\d{2}-\d{2})`
)

var (
	datePattern = regexp.MustCompile(`(?i)\b` + dateText + `\b`)
	ordinal     = regexp.MustCompile(`(?i)(\d)(st|nd|rd|th)\b`)
	clock       = regexp.MustCompile(`(?i)\b(\d{1,2})(?::(\d{2}))?\s*(a\.?m\.?|p\.?m\.?)(\s*\(?(` +
		`(?:U\.S\. )?(?:Eastern|Central|Mountain|Pacific)(?: (?:Standard|Daylight))?(?: Time)?|` +
		`New York time|London time|Amsterdam time|GMT|UTC|CET|CEST|[ECMP][SD]?T)\b\)?)?`)
)

func parseDate(raw string) string {
	raw = strings.NewReplacer(",", "", "Sept ", "Sep ").Replace(raw)

	raw = ordinal.ReplaceAllString(raw, "$1")
	for _, layout := range []string{time.DateOnly, "January 2 2006", "Jan 2 2006", "2 January 2006", "2 Jan 2006"} {
		if date, err := time.Parse(layout, raw); err == nil {
			return date.Format(time.DateOnly)
		}
	}

	return ""
}

func callTime(text string) (string, string) {
	match := clock.FindStringSubmatch(text)
	if match == nil {
		return "", ""
	}

	minute := match[2]
	if minute == "" {
		minute = "00"
	}

	meridiem := strings.ToUpper(strings.ReplaceAll(match[3], ".", ""))

	value, err := time.Parse("3:04PM", match[1]+":"+minute+meridiem)
	if err != nil {
		return "", ""
	}

	return value.Format("15:04"), match[5]
}
