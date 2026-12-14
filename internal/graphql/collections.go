package graphql

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/rsql"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// DB is the slice of pgx the resolvers need, so a test can supply a pool
// without the whole application.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// collectionSpec describes one Elide collection: where it lives, how it is
// selected, which filter and sort paths it accepts, and its default order.
// Filtering, sorting and paging go through the store's list spec, the same
// renderer the management API uses; the field maps are the injection barrier,
// so a path that is not in them never reaches the SQL text.
type collectionSpec struct {
	store.ListSpec // Table, Attrs and Sorts; Base stays empty
	selectList     string
	order          []store.SortKey
}

// The relationship filters the UI sends. The correlated subquery is why a
// workspace can be filtered by a tag or by the status of one of its jobs.
var (
	workspaceTagIDFilter = store.Attr{Expr: "wt.tag_id", From: "workspacetag wt", Where: "wt.workspace_id = workspace.id"}
	workspaceTagFilter   = store.Attr{Expr: "wt.tag_value", From: "workspacetag wt", Where: "wt.workspace_id = workspace.id"}
	workspaceJobFilter   = store.Attr{Expr: "j.status", From: "job j", Where: "j.workspace_id = workspace.id"}
)

var organizationSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "organization",
		Attrs: map[string]store.Attr{
			"id":            {Expr: "id"},
			"name":          {Expr: "name"},
			"description":   {Expr: "description"},
			"disabled":      {Expr: "disabled", Kind: store.KindBool},
			"executionMode": {Expr: "execution_mode"},
			"icon":          {Expr: "icon"},
			"project.name": {
				Expr: "p.name", From: "project p", Where: "p.organization_id = organization.id",
			},
			"workspace.name": {
				Expr: "w.name", From: "workspace w", Where: "w.organization_id = organization.id",
			},
			"notification_configuration.id": {
				Expr: "n.id", From: "notification_configuration n", Where: "n.organization_id = organization.id",
			},
		},
		Sorts: map[string]string{
			"id": "id", "name": "name", "description": "description", "disabled": "disabled",
			"executionMode": "execution_mode", "icon": "icon",
		},
	},
	selectList: "id, name, description, disabled, execution_mode, icon",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var workspaceSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "workspace",
		Attrs: map[string]store.Attr{
			"id":                     {Expr: "id"},
			"name":                   {Expr: "name"},
			"description":            {Expr: "description"},
			"source":                 {Expr: "source"},
			"branch":                 {Expr: "branch"},
			"folder":                 {Expr: "folder"},
			"terraformVersion":       {Expr: "terraform_version"},
			"iacType":                {Expr: "iac_type"},
			"lastJobStatus":          {Expr: "last_job_status"},
			"lastJobDate":            {Expr: "last_job_date"},
			"locked":                 {Expr: "locked", Kind: store.KindBool},
			"policyComplianceStatus": {Expr: "policy_compliance_status"},
			"project.id":             {Expr: "project_id"},
			"workspaceTag.tagId":     workspaceTagIDFilter,
			"workspaceTag.value":     workspaceTagFilter,
			"job.status":             workspaceJobFilter,
		},
		Sorts: map[string]string{
			"id": "id", "name": "name", "description": "description", "source": "source",
			"branch": "branch", "folder": "folder", "terraformVersion": "terraform_version",
			"iacType": "iac_type", "lastJobStatus": "last_job_status",
			"lastJobDate": "last_job_date", "locked": "locked",
			"policyComplianceStatus": "policy_compliance_status", "project.id": "project_id",
		},
	},
	selectList: `id, name, description, source, branch, folder,
		to_char(last_job_date AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS last_job_date,
		terraform_version, iac_type, last_job_status, locked, policy_compliance_status,
		allow_remote_apply, execution_mode, project_id`,
	order: []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var projectSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "project",
		Attrs: map[string]store.Attr{
			"id":          {Expr: "id"},
			"name":        {Expr: "name"},
			"description": {Expr: "description"},
		},
		Sorts: map[string]string{"id": "id", "name": "name", "description": "description"},
	},
	selectList: "id, name, description",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var workspaceTagSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "workspacetag",
		Attrs: map[string]store.Attr{
			"id":     {Expr: "id"},
			"tagId":  {Expr: "tag_id"},
			"value":  {Expr: "tag_value"},
			"tag.id": {Expr: "tag_id"},
		},
		Sorts: map[string]string{"id": "id", "tagId": "tag_id", "value": "tag_value", "tag.id": "tag_id"},
	},
	selectList: "id, tag_id, tag_value",
	order:      []store.SortKey{{Column: "id"}},
}

var jobSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "job",
		Attrs: map[string]store.Attr{
			"id":      {Expr: "id"},
			"status":  {Expr: "status"},
			"command": {Expr: "command"},
		},
		Sorts: map[string]string{"id": "id", "status": "status", "command": "command"},
	},
	selectList: `id, status, command,
		to_char(created_date AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS created_date`,
	order: []store.SortKey{{Column: "id", Desc: true}},
}

var templateSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "template",
		Attrs: map[string]store.Attr{
			"id":          {Expr: "id"},
			"name":        {Expr: "name"},
			"description": {Expr: "description"},
			"version":     {Expr: "version"},
		},
		Sorts: map[string]string{"id": "id", "name": "name", "description": "description", "version": "version"},
	},
	selectList: "id, name, description, version",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var projectAccessSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "project_access",
		Attrs: map[string]store.Attr{
			"id":   {Expr: "id"},
			"name": {Expr: "name"},
			"role": {Expr: "role"},
		},
		Sorts: map[string]string{"id": "id", "name": "name", "role": "role"},
	},
	selectList: "id, name, role, manage_workspace, manage_state, manage_job, plan_job, approve_job, destroy_job",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var accessSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "access",
		Attrs: map[string]store.Attr{
			"id":   {Expr: "id"},
			"name": {Expr: "name"},
			"role": {Expr: "role"},
		},
		Sorts: map[string]string{"id": "id", "name": "name", "role": "role"},
	},
	selectList: "id, name, role, manage_workspace, manage_state, plan_job, approve_job, destroy_job",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var notificationConfigurationSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "notification_configuration",
		Attrs: map[string]store.Attr{
			"id":             {Expr: "id"},
			"name":           {Expr: "name"},
			"description":    {Expr: "description"},
			"channelType":    {Expr: "channel_type"},
			"destinationUrl": {Expr: "destination_url"},
			"active":         {Expr: "active", Kind: store.KindBool},
			"messageStyle":   {Expr: "message_style"},
			"workspace.id":   {Expr: "workspace_id"},
		},
		Sorts: map[string]string{
			"id": "id", "name": "name", "description": "description", "channelType": "channel_type",
			"destinationUrl": "destination_url", "active": "active", "messageStyle": "message_style",
			"workspace.id": "workspace_id",
		},
	},
	selectList: "id, name, description, channel_type, destination_url, active, message_style, workspace_id",
	order:      []store.SortKey{{Column: "name"}, {Column: "id"}},
}

var notificationTriggerSpec = collectionSpec{
	ListSpec: store.ListSpec{
		Table: "notification_trigger",
		Attrs: map[string]store.Attr{
			"id":        {Expr: "id"},
			"jobStatus": {Expr: "job_status"},
		},
		Sorts: map[string]string{"id": "id", "jobStatus": "job_status"},
	},
	selectList: "id, job_status",
	order:      []store.SortKey{{Column: "id"}},
}

// listArgs are the arguments every Elide connection accepts.
type listArgs struct {
	IDs    []string
	Filter *string
	First  *StringOrInt
	After  *StringOrInt
	Sort   *string
}

// page is one loaded collection page plus the offset it started at, which is
// what the edge cursors are derived from.
type page[T any] struct {
	Nodes  []T
	Info   *PageInfo
	Offset int64
}

func (p page[T]) edges() []string {
	cursors := make([]string, len(p.Nodes))
	for i := range p.Nodes {
		cursors[i] = strconv.FormatInt(p.Offset+int64(i), 10)
	}
	return cursors
}

// build renders the count and page queries. Filter and sort values go through
// the spec's whitelist; the cursor is an offset, as Elide's is.
func (s collectionSpec) build(scope string, scopeArgs []any, args listArgs) (sqlText, countText string, sqlArgs []any, offset int64, err error) {
	limit, offset, err := parsePage(args.First.Int(), afterString(args.After))
	if err != nil {
		return "", "", nil, 0, err
	}

	var filter rsql.Node
	if args.Filter != nil && strings.TrimSpace(*args.Filter) != "" {
		filter, err = rsql.Parse(*args.Filter)
		if err != nil {
			return "", "", nil, 0, err
		}
		// Elide rejects a filter on an attribute it does not know; the
		// management API widens instead, so check before rendering.
		if !s.Supports(filter) {
			return "", "", nil, 0, fmt.Errorf("%w: filter names an unmodelled attribute or operator", rsql.ErrSyntax)
		}
	}

	var where []string
	values := make([]any, 0, len(scopeArgs)+len(args.IDs)+4)
	if scope != "" {
		where = append(where, scope)
		values = append(values, scopeArgs...)
	}
	if len(args.IDs) > 0 {
		values = append(values, args.IDs)
		where = append(where, fmt.Sprintf("id = ANY($%d)", len(values)))
	}
	// Base is empty on these specs, so this only numbers the filter's
	// placeholders after the scope and ids already bound above.
	filterSQL, values, err := s.Where(values, filter)
	if err != nil {
		return "", "", nil, 0, err
	}
	if filterSQL != "" {
		where = append(where, filterSQL)
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	orders := s.order
	if args.Sort != nil && strings.TrimSpace(*args.Sort) != "" {
		orders, err = s.ParseSort(*args.Sort)
		if err != nil {
			return "", "", nil, 0, err
		}
	}

	countText = "SELECT count(*) FROM " + s.Table + whereSQL
	sqlText = "SELECT " + s.selectList + " FROM " + s.Table + whereSQL
	if orderBy := s.OrderBy(orders); orderBy != "" {
		sqlText += " ORDER BY " + orderBy
	}
	sqlText += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(values)+1, len(values)+2)
	sqlArgs = append(values, limit, offset)
	return sqlText, countText, sqlArgs, offset, nil
}

func loadPage[T any](ctx context.Context, db DB, spec collectionSpec, scope string, scopeArgs []any, args listArgs) (page[T], error) {
	sqlText, countText, sqlArgs, offset, err := spec.build(scope, scopeArgs, args)
	if err != nil {
		return page[T]{}, err
	}

	var total int
	countArgs := sqlArgs[:len(sqlArgs)-2]
	if err := db.QueryRow(ctx, countText, countArgs...).Scan(&total); err != nil {
		return page[T]{}, fmt.Errorf("count %s: %w", spec.Table, err)
	}

	rows, err := db.Query(ctx, sqlText, sqlArgs...)
	if err != nil {
		return page[T]{}, fmt.Errorf("list %s: %w", spec.Table, err)
	}
	nodes, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[T])
	if err != nil {
		return page[T]{}, fmt.Errorf("scan %s: %w", spec.Table, err)
	}

	info := &PageInfo{
		HasNextPage:     offset+int64(len(nodes)) < int64(total),
		HasPreviousPage: offset > 0,
		TotalRecords:    total,
	}
	if len(nodes) > 0 {
		start := strconv.FormatInt(offset, 10)
		end := strconv.FormatInt(offset+int64(len(nodes))-1, 10)
		info.StartCursor = &start
		info.EndCursor = &end
	}
	return page[T]{Nodes: nodes, Info: info, Offset: offset}, nil
}

func afterString(after *StringOrInt) *string {
	if after == nil {
		return nil
	}
	value := string(*after)
	return &value
}

// Elide's offset paging: first is the page size, after the decimal offset to
// start at. A page above the maximum is rejected rather than clamped.
const (
	defaultPageSize int64 = 500
	maxPageSize     int64 = 10000
)

func parsePage(first *int, after *string) (limit, offset int64, err error) {
	limit = defaultPageSize
	if first != nil && *first > 0 {
		limit = int64(*first)
	}
	if limit > maxPageSize {
		return 0, 0, fmt.Errorf("page size %d exceeds the maximum of %d", limit, maxPageSize)
	}
	if after == nil || *after == "" {
		return limit, 0, nil
	}
	offset, err = strconv.ParseInt(strings.TrimSpace(*after), 10, 64)
	if err != nil || offset < 0 {
		return 0, 0, fmt.Errorf("invalid page offset %q", *after)
	}
	return limit, offset, nil
}

// idsFrom drops the nils a nullable list element allows.
func idsFrom(ids []*string) []string {
	if len(ids) == 0 {
		return nil
	}
	values := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != nil {
			values = append(values, *id)
		}
	}
	return values
}

// The generated edge types differ per entity, so each connection needs its own
// tiny wrapper. Cursors are offsets, which is what the UI passes back as
// `after`.

func workspaceEdges(p page[Workspace]) []WorkspaceEdge {
	cursors := p.edges()
	edges := make([]WorkspaceEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = WorkspaceEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func projectEdges(p page[Project]) []ProjectEdge {
	cursors := p.edges()
	edges := make([]ProjectEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = ProjectEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func workspaceTagEdges(p page[WorkspaceTag]) []WorkspaceTagEdge {
	cursors := p.edges()
	edges := make([]WorkspaceTagEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = WorkspaceTagEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func jobEdges(p page[Job]) []JobEdge {
	cursors := p.edges()
	edges := make([]JobEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = JobEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func templateEdges(p page[Template]) []TemplateEdge {
	cursors := p.edges()
	edges := make([]TemplateEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = TemplateEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func projectAccessEdges(p page[ProjectAccess]) []ProjectAccessEdge {
	cursors := p.edges()
	edges := make([]ProjectAccessEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = ProjectAccessEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func accessEdges(p page[Access]) []AccessEdge {
	cursors := p.edges()
	edges := make([]AccessEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = AccessEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func notificationConfigurationEdges(p page[NotificationConfiguration]) []NotificationConfigurationEdge {
	cursors := p.edges()
	edges := make([]NotificationConfigurationEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = NotificationConfigurationEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

func notificationTriggerEdges(p page[NotificationTrigger]) []NotificationTriggerEdge {
	cursors := p.edges()
	edges := make([]NotificationTriggerEdge, len(p.Nodes))
	for i := range p.Nodes {
		edges[i] = NotificationTriggerEdge{Node: &p.Nodes[i], Cursor: cursors[i]}
	}
	return edges
}

// streamEvents forwards the bus events a subscription asked for, and closes the
// stream when the client disconnects.
func streamEvents(ctx context.Context, r *Resolver, keep func(jobstatus.Event) bool) (<-chan *JobStatusEvent, error) {
	if r.events == nil {
		return nil, errors.New("subscriptions are not configured: set a Redis URL")
	}
	events, err := r.events.SubscribeJobStatus(ctx)
	if err != nil {
		return nil, err
	}

	out := make(chan *JobStatusEvent)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					return
				}
				if !keep(event) {
					continue
				}
				select {
				case out <- &JobStatusEvent{JobID: int(event.JobID), WorkspaceID: event.WorkspaceID, Status: event.Status}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}
