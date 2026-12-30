package dividend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/edgar/parser"
)

const datePattern = `(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{1,2},\s+\d{4}`

var (
	amountPattern      = regexp.MustCompile(`(?i)(?:dividend|dividends)[^$]{0,180}\$([0-9]+(?:\.[0-9]+)?)\s*(?:per|a)\s+share`)
	exDatePattern      = regexp.MustCompile(`(?i)ex[- ]dividend(?: date)?\s*(?:is|:)?\s*(` + datePattern + `)`)
	recordDatePattern  = regexp.MustCompile(`(?i)record date\s*(?:is|:)?\s*(` + datePattern + `)`)
	payableDatePattern = regexp.MustCompile(`(?i)payable(?: date)?\s*(?:is|on|:)?\s*(` + datePattern + `)`)
)

// Extract extracts dividend information from one parsed filing. It reads only
// the source path recorded by that filing and never discovers other files.
func Extract(ctx context.Context, parsedDir, filingsDir string,
	filing *parser.ParsedFiling,
) ([]Event, []Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	return filingData(parsedDir, filingsDir, filing)
}

// filingData extracts events and observations from a parsed filing.
func filingData(parsedDir, filingsDir string, filing *parser.ParsedFiling) ([]Event, []Observation, error) {
	var (
		events       []Event
		observations []Observation
	)

	for _, instance := range filing.Instances {
		contexts := make(map[string]parser.FactContext, len(instance.Contexts))
		for _, context := range instance.Contexts {
			contexts[context.ID] = context
		}

		for _, fact := range instance.Facts {
			kind := ""

			switch fact.Concept.Local {
			case "CommonStockDividendsPerShareDeclared":
				kind = "per_share_declared"
			case "DividendsCommonStockCash", "PaymentsOfDividendsCommonStock":
				kind = "cash_paid"
			}

			if kind == "" {
				continue
			}

			period := ""
			if context, ok := contexts[fact.ContextRef]; ok {
				period = context.Instant
				if period == "" {
					period = context.EndDate
				}
			}

			observation := Observation{
				Kind: kind, Period: period, ContextID: fact.ContextRef,
				Value: fact.Value, Unit: fact.UnitRef,
				Accession:  filing.Metadata.Accession,
				FormType:   filing.Metadata.FormType,
				FilingDate: filing.Metadata.FilingDate,
			}
			if context, ok := contexts[fact.ContextRef]; ok {
				observation.ContextStart = context.StartDate

				observation.ContextEnd = context.EndDate
				if observation.ContextEnd == "" {
					observation.ContextEnd = context.Instant
				}
			}

			observations = append(observations, observation)
		}
	}

	source, err := sourcePath(parsedDir, filingsDir, filing)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return events, observations, nil
		}

		return nil, observations, err
	}

	file, err := os.Open(source) // #nosec G703 -- sourcePath validates the path.
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return events, observations, nil
		}

		return nil, observations, err
	}

	defer func() { _ = file.Close() }()

	for index, document := range filing.Documents {
		if document.ContentLength <= 0 {
			continue
		}

		data, err := io.ReadAll(io.NewSectionReader(file, document.ContentOffset,
			document.ContentLength))
		if err != nil {
			return nil, observations, err
		}

		text := cleanText(data)

		match := amountPattern.FindStringSubmatchIndex(text)
		if match == nil {
			continue
		}

		amount := text[match[2]:match[3]]
		events = append(events, eventFromText(filing, index, text, amount))
	}

	return events, observations, nil
}

func eventFromText(filing *parser.ParsedFiling, document int, text, amount string) Event {
	source := Source{
		Accession: filing.Metadata.Accession,
		FormType:  filing.Metadata.FormType, FilingDate: filing.Metadata.FilingDate,
		Document: strconv.Itoa(document), Evidence: evidence(text),
	}
	event := Event{
		DeclarationDate: filing.Metadata.FilingDate, AmountPerShare: amount,
		Currency: "USD", Type: "cash_common", Status: "announced",
		Confidence: "medium", Sources: []Source{source},
	}
	event.ExDate = labeledDate(exDatePattern, text)
	event.RecordDate = labeledDate(recordDatePattern, text)
	event.PayableDate = labeledDate(payableDatePattern, text)
	event.ID = eventID(filing.Metadata.Accession, event)

	return event
}

// Replace each '<' through the next '>' with one space in the document
// buffer. Keep unmatched text and decode entities only after removing tags.
func cleanText(data []byte) string {
	text := data[:0]

	for {
		start := bytes.IndexByte(data, '<')
		if start < 0 {
			break
		}

		end := bytes.IndexByte(data[start:], '>')
		if end < 0 {
			break
		}

		text = append(text, data[:start]...)
		text = append(text, ' ')
		data = data[start+end+1:]
	}

	value := html.UnescapeString(string(append(text, data...)))

	return strings.Join(strings.Fields(value), " ")
}

func labeledDate(pattern *regexp.Regexp, text string) string {
	match := pattern.FindStringSubmatch(text)
	if len(match) == 2 {
		return match[1]
	}

	return ""
}

func evidence(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > 320 {
		return text[:320] + "..."
	}

	return text
}

func eventID(accession string, event Event) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		accession,
		event.DeclarationDate, event.ExDate, event.RecordDate,
		event.PayableDate, event.AmountPerShare,
	}, "|")))

	return hex.EncodeToString(sum[:])[:16]
}

func sourcePath(parsedDir, filingsDir string, filing *parser.ParsedFiling) (string, error) {
	switch filing.SourceBase {
	case "absolute":
		resolved, err := filepath.Abs(filing.SourcePath)
		if err != nil {
			return "", err
		}

		return resolved, nil
	case "filings":
		if filingsDir == "" {
			filingsDir = filepath.Join(filepath.Dir(parsedDir), "filings")
		}

		root, err := filepath.Abs(filingsDir)
		if err != nil {
			return "", err
		}

		source, err := filepath.Abs(filepath.Join(root,
			filepath.FromSlash(filing.SourcePath)))
		if err != nil {
			return "", err
		}

		relative, err := filepath.Rel(root, source)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return "", os.ErrNotExist
		}

		return source, nil
	default:
		return "", os.ErrNotExist
	}
}
