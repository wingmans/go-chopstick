package store

import "testing"

func TestArchivedNewsAppearsAfterReplayedEvents(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	store, _, err := Initialize(ctx, t.TempDir()+"/feed.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	if err := store.Apply(ctx, 1, "old-event", Item{AccessionNumber: "archived"}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.db.ExecContext(ctx, "UPDATE feed_items SET stream_sequence = -1"); err != nil {
		t.Fatal(err)
	}

	if err := store.Apply(ctx, 1, "new-event", Item{AccessionNumber: "current"}); err != nil {
		t.Fatal(err)
	}

	items, err := store.List(ctx, Filter{})
	if err != nil || len(items) != 2 || items[0].Sequence != 1 || items[1].Sequence != -1 {
		t.Fatalf("list news: items=%+v, err=%v", items, err)
	}

	item, err := store.Get(ctx, "archived")
	if err != nil || item.Sequence != -1 {
		t.Fatalf("read archived item: item=%+v, err=%v", item, err)
	}
}

func TestStoreOrdersByStreamSequenceAndFilters(t *testing.T) {
	t.Parallel()

	store, created, err := Initialize(t.Context(), t.TempDir()+"/feed.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	if !created {
		t.Fatal("new database was not reported as created")
	}

	for sequence, event := range map[uint64]Item{
		4: {
			AccessionNumber: "first", CIK: "1", FormType: "10-Q",
			FilingDate: "2026-01-01", SourceFeed: "ATOM",
		},
		9: {
			AccessionNumber: "second", CIK: "2", FormType: "10-K",
			FilingDate: "2026-01-02", SourceFeed: "BATCH",
			Selected: true,
		},
	} {
		if err := store.Apply(t.Context(), sequence,
			"event:"+event.AccessionNumber, event); err != nil {
			t.Fatal(err)
		}
	}

	items, err := store.List(t.Context(), Filter{FormType: "10-K"})
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 1 || items[0].Sequence != 9 {
		t.Fatalf("filtered items = %#v", items)
	}

	filters := []Filter{
		{Query: "eco"},
		{CIK: "2"},
		{Selection: "selected"},
		{From: "2026-01-02"},
		{To: "2026-01-01"},
	}

	for _, filter := range filters {
		items, err := store.List(t.Context(), filter)
		if err != nil {
			t.Fatal(err)
		}

		if len(items) != 1 {
			t.Fatalf("filter %+v returned %#v", filter, items)
		}
	}

	item, err := store.Get(t.Context(), "second")
	if err != nil {
		t.Fatal(err)
	}

	if item.Sequence != 9 || !item.Selected {
		t.Fatalf("news item = %#v", item)
	}
}
