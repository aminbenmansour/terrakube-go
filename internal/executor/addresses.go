package executor

import (
	"context"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// jobAddressArguments turns the run's address rows into Terraform flags. The
// address table is the source of truth, as upstream's ExecutorService reads it.
func jobAddressArguments(ctx context.Context, querier store.Querier, jobID int64) ([]string, error) {
	rows, err := querier.ListAddressesByJob(ctx, jobID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	args := make([]string, 0, 2*len(rows))
	for _, row := range rows {
		switch strings.ToUpper(row.Type) {
		case "TARGET":
			args = append(args, "-target", row.Name)
		case "REPLACE":
			args = append(args, "-replace", row.Name)
		}
	}
	return args, nil
}
