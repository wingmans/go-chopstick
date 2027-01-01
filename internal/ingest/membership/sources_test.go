package membership

import "testing"

func TestDirectSyncRejectsImportOnlyAndUnsupportedIndexes(t *testing.T) {
	for _, index := range []string{"nasdaq100", "unknown", "sp500", "russell1000", "russell2500"} {
		opts := SyncOptions{Indexes: []string{index}}
		if err := opts.Resolve(); (err != nil) != (index == "nasdaq100" || index == "unknown") {
			t.Errorf("%s: %v", index, err)
		}
	}
}
