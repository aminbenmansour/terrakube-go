package executor

import (
	"context"
	"reflect"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type addressQuerier struct {
	store.Querier
	rows []store.Address
	err  error
}

func (a addressQuerier) ListAddressesByJob(context.Context, int64) ([]store.Address, error) {
	return a.rows, a.err
}

func TestJobAddressArguments(t *testing.T) {
	q := addressQuerier{rows: []store.Address{
		{Name: "aws_s3_bucket.b", Type: "REPLACE"},
		{Name: `aws_instance.server["web"]`, Type: "target"},
	}}
	args, err := jobAddressArguments(context.Background(), q, 7)
	if err != nil {
		t.Fatalf("jobAddressArguments() = %v", err)
	}
	want := []string{"-replace", "aws_s3_bucket.b", "-target", `aws_instance.server["web"]`}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}
}

func TestJobAddressArgumentsWithoutRows(t *testing.T) {
	args, err := jobAddressArguments(context.Background(), addressQuerier{}, 7)
	if err != nil || args != nil {
		t.Errorf("args = %v, %v; want no flags", args, err)
	}
}
