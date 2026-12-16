package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type historyStub struct {
	store.Querier
	workspace store.Workspace
	history   []store.History
}

func (s *historyStub) GetWorkspace(_ context.Context, id string) (store.Workspace, error) {
	if id == s.workspace.ID {
		return s.workspace, nil
	}
	return store.Workspace{}, pgx.ErrNoRows
}

func (s *historyStub) ListHistoryByWorkspace(_ context.Context, workspaceID string) ([]store.History, error) {
	items := []store.History{}
	for _, entry := range s.history {
		if entry.WorkspaceID == workspaceID {
			items = append(items, entry)
		}
	}
	return items, nil
}

func historyStr(v string) *string { return &v }

func TestWorkspaceDetailIncludesHistory(t *testing.T) {
	stub := &historyStub{
		workspace: store.Workspace{ID: scheduleWorkspace, Name: "ws", OrganizationID: scheduleOrg},
		history: []store.History{{
			ID:           "70000000-0000-4000-8000-00000000000d",
			WorkspaceID:  scheduleWorkspace,
			JobReference: historyStr("12"),
			Output:       historyStr("http://api/tfstate/v1/organization/o/workspace/w/state/h.json"),
			Serial:       3,
			Md5:          "abc123",
			Lineage:      "lin-1",
			CreatedDate:  pgtype.Timestamptz{Valid: true},
			CreatedBy:    historyStr("alice@example.com"),
		}},
	}
	handler := New(Deps{Store: stub, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/organization/"+scheduleOrg+"/workspace/"+scheduleWorkspace+"?include=history", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
	}

	body := rec.Body.String()
	if !strings.Contains(body, `"history"`) {
		t.Errorf("workspace relationships lack history: %s", body)
	}
	if !strings.Contains(body, `"type":"history"`) {
		t.Errorf("included lacks the history resource: %s", body)
	}
	if !strings.Contains(body, `"jobReference":"12"`) || !strings.Contains(body, `"serial":3`) {
		t.Errorf("history attributes missing: %s", body)
	}
}
