package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"wingman.com/chopstick/internal/edgar/events"
	news "wingman.com/chopstick/internal/edgar/news/store"
)

func (h *adminHandler) requestDownload(ctx context.Context, accession string) error {
	if accession == "" {
		return errors.New("filing accession is required")
	}

	store, err := news.OpenReadOnly(ctx, h.config.NewsDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	item, err := store.Get(ctx, accession)
	if err != nil {
		return err
	}

	bus, err := events.Inspect(ctx, h.config.NATSURL)
	if err != nil {
		return err
	}
	defer func() { _ = bus.Close() }()

	return publishNewsDownload(ctx, bus, item)
}

func publishNewsDownload(ctx context.Context, publisher events.Publisher,
	item news.Item,
) error {
	selected := true
	event := events.Event{
		SchemaVersion:   events.EventSchemaVersion,
		EventID:         "filing.requested:" + item.AccessionNumber,
		AccessionNumber: item.AccessionNumber,
		CIK:             item.CIK,
		CompanyName:     item.CompanyName,
		FormType:        item.FormType,
		FilingDate:      item.FilingDate,
		FilingPath:      item.FilingPath,
		FilingURL:       item.FilingURL,
		SourceFeed:      item.SourceFeed,
		Timestamp:       time.Now().UTC(),
		Selected:        &selected,
		SelectionReason: "requested from the news feed",
		SelectionMode:   "on-demand",
		SelectionSet:    item.SelectionSet,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return publisher.Publish(ctx,
		events.SubjectFor(events.SelectedSubject, event.FormType),
		event.EventID, payload)
}
