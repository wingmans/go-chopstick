package operator

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"wingmans/chopstick/internal/register"
)

func RegisterStatus(ctx context.Context, output io.Writer, store register.Register, source string) error {
	out := bufio.NewWriter(output)

	imports, err := store.SourceStatus(ctx, source)
	if err != nil {
		return err
	}

	if len(imports) == 0 {
		fmt.Fprintln(out, "No SEC snapshots recorded.")
	}

	for _, snapshot := range imports {
		fmt.Fprintf(out, "%s %s: %d records", snapshot.Source, snapshot.ObservedOn, snapshot.RowCount)

		if snapshot.SyncedAt.Valid {
			fmt.Fprintf(out, ", downloaded %s", snapshot.SyncedAt.String)
		}

		if snapshot.ImportedAt.Valid {
			fmt.Fprintf(out, ", imported %s", snapshot.ImportedAt.String)
		}

		if snapshot.LastError.Valid {
			fmt.Fprintf(out, ", error: %s", snapshot.LastError.String)
		}

		fmt.Fprintln(out)
	}

	fmt.Fprintf(out, "%d SEC snapshots shown\n", len(imports))

	return out.Flush()
}
