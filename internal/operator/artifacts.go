package operator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/artifacts"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/web/components/artifactviewer"
)

func runArtifacts(ctx context.Context, output io.Writer, cfg ArtifactsConfig) error {
	destination := filepath.Join(cfg.ArtifactsDir, cfg.CIK, cfg.Accession)
	if cfg.Operation == "serve" {
		return serveArtifacts(ctx, output, cfg, destination)
	}

	if cfg.Operation == "clean" {
		action, clean := "removed", artifacts.RemoveBundle
		if cfg.Noop {
			action, clean = "would remove", artifacts.ValidateBundle
		}

		if err := clean(destination, cfg.CIK, cfg.Accession); err != nil {
			return err
		}

		_, err := fmt.Fprintf(output, "%s 1 bundle at %s\n", action, destination)

		return err
	}

	parsedPath := filepath.Join(cfg.ParsedDir, cfg.CIK, cfg.Accession,
		"filing.json")

	filing, err := parser.LoadParsedFiling(parsedPath)
	if err != nil {
		return err
	}

	if cfg.Operation == "list" {
		writer := bufio.NewWriter(output)
		fmt.Fprintln(writer, "SEQ\tTYPE\tBYTES\tFILENAME\tDESCRIPTION")

		for _, document := range filing.Documents {
			fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\n", document.Sequence,
				document.Type, document.ContentLength, document.Filename,
				document.Description)
		}

		return writer.Flush()
	}

	source, err := artifactSourcePath(cfg.FilingsDir, filing)
	if err != nil {
		return err
	}

	matches, err := parser.SourceFingerprintMatches(ctx, source)
	if err != nil {
		return err
	}

	if !matches {
		return errors.New("raw source changed since parsing; parse it again")
	}

	selection := artifacts.Selection{All: cfg.All, Types: cfg.Types, Filenames: cfg.Filenames}
	if cfg.Noop {
		documents, err := artifacts.PlanExtraction(filing, destination, selection)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(output, "Would extract %d documents to %s\n", len(documents), destination)

		return err
	}

	manifest, err := artifacts.Extract(ctx, filing, source, destination, selection)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(output, "extracted %d documents (%d bytes) to %s\n",
		len(manifest.Documents), manifest.TotalBytes, destination)

	return err
}

func validateViewerAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("--address must be host:port: %w", err)
	}

	if !strings.EqualFold(host, "localhost") {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return errors.New("--address must use a loopback host")
		}
	}

	return nil
}

func serveArtifacts(ctx context.Context, output io.Writer, cfg ArtifactsConfig,
	destination string,
) error {
	handler, err := artifactviewer.Open(ctx, destination, cfg.CIK, cfg.Accession, nil, "")
	if err != nil {
		return err
	}

	listenConfig := net.ListenConfig{}

	listener, err := listenConfig.Listen(ctx, "tcp", cfg.Address)
	if err != nil {
		return fmt.Errorf("listen for artifact viewer: %w", err)
	}

	if _, err := fmt.Fprintf(output, "viewing %s at http://%s (press Ctrl-C to stop)\n",
		destination, listener.Addr()); err != nil {
		_ = listener.Close()

		return err
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return serveArtifactHTTP(ctx, server, listener)
}

func serveArtifactHTTP(ctx context.Context, server *http.Server, listener net.Listener) error {
	done := make(chan error, 1)

	go func() {
		err := server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			done <- fmt.Errorf("serve artifact viewer: %w", err)

			return
		}

		done <- nil
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		err := server.Shutdown(shutdown)
		if err != nil {
			err = errors.Join(err, server.Close())
		}

		return errors.Join(err, <-done)
	}
}

func artifactSourcePath(filingsDir string, filing *parser.ParsedFiling,
) (string, error) {
	switch filing.SourceBase {
	case "absolute":
		return filing.SourcePath, nil
	case "filings":
		path := filepath.Join(filingsDir, filepath.FromSlash(filing.SourcePath))

		relative, err := filepath.Rel(filingsDir, path)
		if err != nil || !filepath.IsLocal(relative) {
			return "", errors.New("parsed source escapes the filings directory")
		}

		return path, nil
	default:
		return "", fmt.Errorf("unsupported parsed source base %q",
			filing.SourceBase)
	}
}
