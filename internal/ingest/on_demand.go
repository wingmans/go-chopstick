package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"wingmans/chopstick/internal/edgar/events"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func (h *adminHandler) requestDownload(ctx context.Context, accession string) error {
	if accession == "" {
		return errors.New("filing accession is required")
	}

	store, err := pollingstore.OpenReadOnly(ctx, h.config.PollingDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	item, err := store.GetFiling(ctx, accession)
	if err != nil {
		return err
	}

	bus, err := events.Connect(ctx, h.config.NATSURL)
	if err != nil {
		return err
	}
	defer func() { _ = bus.Close() }()

	return publishNewsDownload(ctx, bus, item)
}

func publishNewsDownload(ctx context.Context, publisher events.Publisher,
	item pollingstore.Filing,
) error {
	now := time.Now().UTC()
	event := events.Event{
		SchemaVersion:   events.EventSchemaVersion,
		EventID:         fmt.Sprintf("filing.requested:%s:%d", item.AccessionNumber, now.UnixNano()),
		AccessionNumber: item.AccessionNumber,
		CIK:             item.CIK,
		CompanyName:     item.CompanyName,
		FormType:        item.FormType,
		FilingDate:      item.FilingDate,
		FilingPath:      item.FilingPath,
		FilingURL:       item.FilingURL,
		SourceFeed:      item.SourceFeed,
		Timestamp:       now,
		SelectionMode:   "on-demand",
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return publisher.Publish(ctx,
		events.SubjectFor(events.RequestedSubject, event.FormType),
		event.EventID, payload)
}
