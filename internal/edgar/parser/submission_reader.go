package parser

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	envelopeDone     = "done"
	envelopeStart    = "start"
	envelopeBetween  = "between"
	submissionEndTag = "</SEC-DOCUMENT>"
	documentEndTag   = "</DOCUMENT>"
	documentStartTag = "<DOCUMENT>"
	pemBeginTag      = "-----BEGIN PRIVACY-ENHANCED MESSAGE-----"
	pemEndTag        = "-----END PRIVACY-ENHANCED MESSAGE-----"
)

// ParseSubmission reads a local .txt SEC envelope and its extracted XBRL instances.
// Envelope errors return an error; extraction limitations are recorded in Status
// and Diagnostics so a readable submission inventory remains available.
func ParseSubmission(ctx context.Context, path string) (*ParsedFiling, error) {
	if filepath.Ext(path) != ".txt" {
		return nil, errors.New("submission must have a .txt extension")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open submission: %w", err)
	}

	defer func() { _ = file.Close() }()

	before, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat submission: %w", err)
	}

	filing, err := ParseSubmissionSource(ctx, SubmissionSource{
		Name: path, Size: before.Size(), Reader: file,
	})
	if err != nil {
		return nil, err
	}

	after, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat parsed submission: %w", err)
	}

	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return nil, errors.New("submission changed while being parsed")
	}

	return filing, nil
}

// SubmissionSource is an SEC submission source that can be read by byte range.
type SubmissionSource struct {
	Name   string
	Size   int64
	Reader io.ReaderAt
}

// ParseSubmissionSource reads a SEC envelope and its extracted XBRL instances
// without requiring the submission to come from the filesystem.
func ParseSubmissionSource(ctx context.Context, source SubmissionSource) (*ParsedFiling, error) {
	result, err := ReadSubmissionInventory(ctx, source)
	if err != nil {
		return nil, err
	}

	if err := result.extractInstances(ctx, source.Reader); err != nil {
		return nil, err
	}

	return result, nil
}

// ReadSubmissionInventory returns the verified envelope and document ranges.
func ReadSubmissionInventory(ctx context.Context, source SubmissionSource) (*ParsedFiling, error) {
	if err := validateSubmissionSource(source); err != nil {
		return nil, err
	}

	hash := sha256.New()

	var result ParsedFiling

	result.SchemaVersion = ParsedSchemaVersion

	result.ParserVersion = ParserVersion
	if source.Name != "" {
		result.SourcePath = filepath.Clean(source.Name)
	}

	result.Status = ParseNoXBRL

	reader := io.NewSectionReader(source.Reader, 0, source.Size)
	if err := readEnvelope(ctx, io.TeeReader(reader, hash), &result); err != nil {
		return nil, fmt.Errorf("read submission %s: %w", source.Name, err)
	}

	result.SourceSHA256 = hex.EncodeToString(hash.Sum(nil))

	return &result, nil
}

func validateSubmissionSource(source SubmissionSource) error {
	if source.Reader == nil {
		return errors.New("submission source reader is nil")
	}

	if source.Size < 0 {
		return errors.New("submission source size is negative")
	}

	if source.Name != "" && filepath.Ext(source.Name) != ".txt" {
		return errors.New("submission must have a .txt extension")
	}

	return nil
}

type envelopeReader struct {
	state          string
	position       int64
	document       SubmissionDocument
	wrapper        string
	contentStarted bool
	contentEnded   bool
}

func readEnvelope(ctx context.Context, source io.Reader, result *ParsedFiling) error {
	reader := bufio.NewReader(source)

	var envelope envelopeReader

	envelope.state = envelopeStart

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}

		if len(line) > 0 {
			start := envelope.position

			envelope.position += int64(len(line))
			if consumeErr := envelope.consume(strings.TrimSpace(line), strings.TrimRight(line, "\r\n"), start, result); consumeErr != nil {
				return fmt.Errorf("byte %d: %w", start, consumeErr)
			}
		}

		if errors.Is(err, io.EOF) {
			break
		}
	}

	if envelope.state != envelopeDone {
		return fmt.Errorf("truncated submission in %s", envelope.state)
	}

	if err := finishSubmissionMetadata(&result.Metadata); err != nil {
		return err
	}

	for _, line := range result.Metadata.Header {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "PUBLIC DOCUMENT COUNT:"); ok {
			count, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil || count != len(result.Documents) {
				result.diagnostic("document_count", "declared document count differs from inventory", "")
			}
		}
	}

	return nil
}

func finishSubmissionMetadata(metadata *FilingMetadata) error {
	metadata.Filers = readFilers(metadata.Header)
	if len(metadata.Filers) > 0 {
		// Store a joint filing once under the first FILER in the SEC header.
		// The same accession can appear under several CIKs in the master index.
		metadata.CIK = metadata.Filers[0].CIK
	}

	if metadata.Accession == "" || metadata.CIK == "" || metadata.FormType == "" {
		return errors.New("submission header is missing accession, CIK, or form type")
	}

	return nil
}

// Read only the envelope header to locate a stored result without extracting XBRL.
func readSubmissionMetadata(ctx context.Context, path string) (FilingMetadata, error) {
	var result ParsedFiling
	if filepath.Ext(path) != ".txt" {
		return result.Metadata, errors.New("submission must have a .txt extension")
	}

	file, err := os.Open(path)
	if err != nil {
		return result.Metadata, err
	}

	defer func() { _ = file.Close() }()

	stat, err := file.Stat()
	if err != nil {
		return result.Metadata, fmt.Errorf("stat submission: %w", err)
	}

	return ReadSubmissionMetadataSource(ctx, SubmissionSource{
		Name: path, Size: stat.Size(), Reader: file,
	})
}

// ReadSubmissionMetadataSource reads only the SEC envelope header without
// requiring the submission to come from the filesystem.
func ReadSubmissionMetadataSource(ctx context.Context, source SubmissionSource) (FilingMetadata, error) {
	if err := validateSubmissionSource(source); err != nil {
		return FilingMetadata{}, err
	}

	return ReadSubmissionHeader(ctx, bufio.NewReader(io.NewSectionReader(source.Reader, 0, source.Size)))
}

// ReadSubmissionHeader reads the SEC header from a plain or decompressed stream.
func ReadSubmissionHeader(ctx context.Context, reader *bufio.Reader) (FilingMetadata, error) {
	var (
		result   ParsedFiling
		envelope envelopeReader
	)

	envelope.state = envelopeStart
	for envelope.state != envelopeBetween {
		if err := ctx.Err(); err != nil {
			return result.Metadata, err
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			return result.Metadata, fmt.Errorf("read submission header: %w", err)
		}

		start := envelope.position

		envelope.position += int64(len(line))
		if err := envelope.consume(strings.TrimSpace(line), strings.TrimRight(line, "\r\n"), start, &result); err != nil {
			return result.Metadata, err
		}
	}

	if err := finishSubmissionMetadata(&result.Metadata); err != nil {
		return result.Metadata, err
	}

	return result.Metadata, nil
}

// ReadSubmissionMetadata reads only the local SEC envelope header.
func ReadSubmissionMetadata(ctx context.Context, path string) (FilingMetadata, error) {
	return readSubmissionMetadata(ctx, path)
}

func (e *envelopeReader) consume(line, raw string, start int64, result *ParsedFiling) error {
	switch e.state {
	case envelopeStart:
		if line == "" {
			return nil
		}

		if line == pemBeginTag {
			e.state = "privacy_header"

			return nil
		}

		if !strings.HasPrefix(line, "<SEC-DOCUMENT>") {
			return errors.New("expected <SEC-DOCUMENT>")
		}

		e.state = "header_start"
	case "privacy_header":
		if strings.HasPrefix(line, "<SEC-DOCUMENT>") {
			e.state = "header_start"
		}
	case "header_start":
		if line == "" {
			return nil
		}

		if !strings.HasPrefix(line, "<SEC-HEADER>") {
			return errors.New("expected <SEC-HEADER>")
		}

		e.state = "header"
	case "header":
		if line == "</SEC-HEADER>" {
			e.state = envelopeBetween

			return nil
		}

		if line == documentStartTag || line == submissionEndTag {
			return errors.New("unclosed SEC header")
		}

		result.Metadata.Header = append(result.Metadata.Header, raw)
		readHeaderField(&result.Metadata, line)
	case envelopeBetween:
		switch line {
		case "":
		case documentStartTag:
			var document SubmissionDocument

			e.document = document
			e.document.Role = "attachment"
			e.wrapper, e.contentStarted, e.contentEnded = "", false, false
			e.state = "document"
		case submissionEndTag:
			e.state = envelopeDone
		default:
			return errors.New("expected <DOCUMENT> or </SEC-DOCUMENT>")
		}
	case "document":
		return e.documentHeader(line)
	case "text":
		return e.documentText(line, start)
	case "document_end":
		if line == "" {
			return nil
		}

		if line != documentEndTag {
			return errors.New("expected </DOCUMENT>")
		}

		result.Documents = append(result.Documents, e.document)
		e.state = envelopeBetween
	case envelopeDone:
		if line != "" && line != pemEndTag {
			return errors.New("unexpected content after </SEC-DOCUMENT>")
		}
	}

	return nil
}

func (e *envelopeReader) documentHeader(line string) error {
	switch {
	case line == "<TEXT>":
		e.document.Offset = e.position
		e.document.ContentOffset = e.position
		e.state = "text"
	case strings.HasPrefix(line, "<TYPE>"):
		e.document.Type = strings.TrimPrefix(line, "<TYPE>")
	case strings.HasPrefix(line, "<SEQUENCE>"):
		e.document.Sequence = strings.TrimPrefix(line, "<SEQUENCE>")
	case strings.HasPrefix(line, "<FILENAME>"):
		e.document.Filename = strings.TrimPrefix(line, "<FILENAME>")
	case strings.HasPrefix(line, "<DESCRIPTION>"):
		e.document.Description = strings.TrimPrefix(line, "<DESCRIPTION>")
	case line == documentStartTag || line == documentEndTag || line == submissionEndTag:
		return errors.New("document is missing <TEXT>")
	}

	return nil
}

func (e *envelopeReader) documentText(line string, start int64) error {
	if line == "</TEXT>" {
		if e.wrapper != "" && !e.contentEnded {
			return errors.New("unclosed payload wrapper")
		}

		e.document.Length = start - e.document.Offset
		if !e.contentEnded {
			e.document.ContentLength = start - e.document.ContentOffset
		}

		e.state = "document_end"

		return nil
	}

	if line == documentEndTag || line == submissionEndTag || line == documentStartTag {
		return errors.New("unclosed document text")
	}

	if e.contentEnded && line != "" {
		return errors.New("content after payload wrapper")
	}

	if !e.contentStarted && line != "" {
		e.contentStarted = true
		if line == "<XML>" || line == "<XBRL>" {
			e.wrapper = strings.Trim(line, "<>")
			e.document.ContentOffset = e.position
		}
	}

	if e.wrapper != "" && line == "</"+e.wrapper+">" {
		e.document.ContentLength = start - e.document.ContentOffset
		e.contentEnded = true
	}

	if strings.Contains(line, "http://www.xbrl.org/2013/inlineXBRL") || strings.Contains(line, "http://www.xbrl.org/2008/inlineXBRL") {
		e.document.Role = "inline_xbrl"
	}

	return nil
}

func readHeaderField(metadata *FilingMetadata, line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}

	value = strings.TrimSpace(value)

	switch key {
	case "ACCESSION NUMBER":
		metadata.Accession = value
	case "CONFORMED SUBMISSION TYPE":
		metadata.FormType = value
	case "FILED AS OF DATE":
		metadata.FilingDate = value
	case "CONFORMED PERIOD OF REPORT":
		metadata.ReportDate = value
	case "ITEM INFORMATION":
		metadata.Items = append(metadata.Items, value)
	case "CENTRAL INDEX KEY":
		if metadata.CIK == "" {
			metadata.CIK = value
		}
	}
}

func (f *ParsedFiling) diagnostic(code, message, document string) {
	f.Diagnostics = append(f.Diagnostics, ParseDiagnostic{Code: code, Message: message, Document: document})
}

func (f *ParsedFiling) extractInstances(ctx context.Context, source io.ReaderAt) error {
	inline, partial := false, false

	for index := range f.Documents {
		if err := ctx.Err(); err != nil {
			return err
		}

		document := &f.Documents[index]
		if document.Role == "inline_xbrl" {
			inline = true
		}

		filename := strings.ToLower(document.Filename)

		isInstance := document.Type == "EX-101.INS" || strings.HasSuffix(filename, "_htm.xml")
		if !isInstance {
			continue
		}

		content, err := io.ReadAll(io.NewSectionReader(source, document.ContentOffset, document.ContentLength))
		if err != nil {
			return fmt.Errorf("read XBRL document %s: %w", document.Filename, err)
		}

		instance, recognized, diagnostics, err := readXBRLWithLegacyNormalization(ctx, content, document.Filename)
		f.Diagnostics = append(f.Diagnostics, diagnostics...)

		if err != nil {
			partial = true

			f.diagnostic("xbrl_error", err.Error(), document.Filename)

			continue
		}

		if !recognized {
			if document.Type == "EX-101.INS" || strings.HasSuffix(document.Filename, "_htm.xml") {
				partial = true

				f.diagnostic("xbrl_error", "expected instance has no XBRL root", document.Filename)
			}

			continue
		}

		document.Role = "xbrl_instance"
		instance.DocumentIndex, instance.Document = index, document.Filename

		f.Instances = append(f.Instances, instance)
		for _, message := range instance.referenceErrors() {
			partial = true

			f.diagnostic("xbrl_reference", message, document.Filename)
		}

		if len(instance.Unsupported) > 0 {
			partial = true

			f.diagnostic("unsupported_xbrl", "unrecognized instance elements retained; tuple interpretation is not supported", document.Filename)
		}
	}

	switch {
	case partial:
		f.Status = ParsePartial
	case len(f.Instances) > 0:
		f.Status = ParseComplete
	case inline:
		f.Status = ParseUnsupported
		f.diagnostic("inline_only", "inline XBRL conversion is not implemented; no extracted instance found", "")
	}

	return ctx.Err()
}

func readFilers(header []string) []SubmissionFiler {
	var result []SubmissionFiler

	active := false

	for _, raw := range header {
		line := strings.TrimSpace(raw)
		if line == "FILER:" {
			var filer SubmissionFiler

			result = append(result, filer)
			active = true

			continue
		}

		if raw == line && strings.HasSuffix(line, ":") {
			active = false
		}

		if !active {
			continue
		}

		filer := &result[len(result)-1]
		filer.Header = append(filer.Header, raw)

		key, value, _ := strings.Cut(line, ":")
		switch key {
		case "CENTRAL INDEX KEY":
			filer.CIK = strings.TrimSpace(value)
		case "COMPANY CONFORMED NAME":
			filer.Name = strings.TrimSpace(value)
		}
	}

	return result
}
