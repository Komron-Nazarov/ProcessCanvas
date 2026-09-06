package execution

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"processcanvas/backend/internal/domain"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidWorkflow   = errors.New("workflow cannot be executed")
	ErrInvalidTransition = errors.New("invalid run transition")
)

type workflowNode struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Label       string `json:"label"`
		Description string `json:"description"`
		Assignee    string `json:"assignee"`
		Duration    string `json:"duration"`
	} `json:"data"`
}

type workflowEdge struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle"`
}

type graph struct {
	start    workflowNode
	nodes    map[string]workflowNode
	outgoing map[string][]workflowEdge
}

type Service struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func canWrite(role string) bool { return role == "owner" || role == "editor" }

func parseGraph(nodesJSON, edgesJSON json.RawMessage) (graph, error) {
	var nodes []workflowNode
	var edges []workflowEdge
	if json.Unmarshal(nodesJSON, &nodes) != nil || json.Unmarshal(edgesJSON, &edges) != nil {
		return graph{}, ErrInvalidWorkflow
	}
	result := graph{nodes: make(map[string]workflowNode, len(nodes)), outgoing: map[string][]workflowEdge{}}
	startCount := 0
	endCount := 0
	for _, node := range nodes {
		if node.ID == "" || strings.TrimSpace(node.Data.Label) == "" {
			return graph{}, ErrInvalidWorkflow
		}
		switch node.Type {
		case "start":
			startCount++
			result.start = node
		case "end":
			endCount++
		case "task", "approval", "condition":
		default:
			return graph{}, ErrInvalidWorkflow
		}
		result.nodes[node.ID] = node
	}
	if startCount != 1 || endCount == 0 || len(result.nodes) != len(nodes) {
		return graph{}, ErrInvalidWorkflow
	}
	for _, edge := range edges {
		if _, ok := result.nodes[edge.Source]; !ok {
			return graph{}, ErrInvalidWorkflow
		}
		if _, ok := result.nodes[edge.Target]; !ok {
			return graph{}, ErrInvalidWorkflow
		}
		result.outgoing[edge.Source] = append(result.outgoing[edge.Source], edge)
	}
	for _, node := range nodes {
		out := result.outgoing[node.ID]
		if node.Type == "end" {
			if len(out) != 0 {
				return graph{}, ErrInvalidWorkflow
			}
			continue
		}
		if node.Type == "condition" {
			yes, no := 0, 0
			for _, edge := range out {
				if edge.SourceHandle == "yes" {
					yes++
				}
				if edge.SourceHandle == "no" {
					no++
				}
			}
			if len(out) != 2 || yes != 1 || no != 1 {
				return graph{}, ErrInvalidWorkflow
			}
		} else if len(out) != 1 {
			return graph{}, ErrInvalidWorkflow
		}
	}
	seen := map[string]bool{}
	queue := []string{result.start.ID}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		for _, edge := range result.outgoing[id] {
			queue = append(queue, edge.Target)
		}
	}
	if len(seen) != len(nodes) {
		return graph{}, ErrInvalidWorkflow
	}
	return result, nil
}

func (s *Service) Start(ctx context.Context, userID, processID string, dueAt *time.Time) (domain.ProcessRun, error) {
	var workspaceID, name, role, actorName string
	var version int
	var nodes, edges json.RawMessage
	err := s.pool.QueryRow(ctx, `SELECT p.workspace_id,p.name,p.current_version,p.nodes,p.edges,wm.role,u.name FROM processes p JOIN workspace_members wm ON wm.workspace_id=p.workspace_id AND wm.user_id=$1 JOIN users u ON u.id=$1 WHERE p.id=$2`, userID, processID).Scan(&workspaceID, &name, &version, &nodes, &edges, &role, &actorName)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ProcessRun{}, ErrNotFound
	}
	if err != nil {
		return domain.ProcessRun{}, err
	}
	if !canWrite(role) {
		return domain.ProcessRun{}, ErrForbidden
	}
	workflow, err := parseGraph(nodes, edges)
	if err != nil {
		return domain.ProcessRun{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.ProcessRun{}, err
	}
	defer tx.Rollback(ctx)
	var run domain.ProcessRun
	err = tx.QueryRow(ctx, `INSERT INTO process_runs(process_id,workspace_id,process_name,process_version,current_node_id,current_node_label,current_node_type,current_assignee,nodes,edges,due_at,started_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id,started_at,updated_at`, processID, workspaceID, name, version, workflow.start.ID, workflow.start.Data.Label, workflow.start.Type, workflow.start.Data.Assignee, nodes, edges, dueAt, userID).Scan(&run.ID, &run.StartedAt, &run.UpdatedAt)
	if err != nil {
		return domain.ProcessRun{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO process_run_events(run_id,event_type,node_id,node_label,actor_id) VALUES($1,'started',$2,$3,$4)`, run.ID, workflow.start.ID, workflow.start.Data.Label, userID)
	if err != nil {
		return domain.ProcessRun{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.ProcessRun{}, err
	}
	run.ProcessID, run.WorkspaceID, run.ProcessName, run.ProcessVersion = processID, workspaceID, name, version
	run.Status, run.CurrentNodeID, run.CurrentNodeLabel, run.CurrentNodeType = "active", workflow.start.ID, workflow.start.Data.Label, workflow.start.Type
	run.CurrentAssignee, run.Nodes, run.Edges, run.DueAt = workflow.start.Data.Assignee, nodes, edges, dueAt
	run.StartedBy, run.StartedByName = userID, actorName
	run.Events = []domain.RunEvent{}
	return run, nil
}

func scanRun(row pgx.Row) (domain.ProcessRun, string, error) {
	var run domain.ProcessRun
	var role string
	err := row.Scan(&run.ID, &run.ProcessID, &run.WorkspaceID, &run.ProcessName, &run.ProcessVersion, &run.Status, &run.CurrentNodeID, &run.CurrentNodeLabel, &run.CurrentNodeType, &run.CurrentAssignee, &run.Nodes, &run.Edges, &run.DueAt, &run.StartedBy, &run.StartedByName, &run.StartedAt, &run.UpdatedAt, &run.CompletedAt, &role)
	return run, role, err
}

const runSelect = `SELECT r.id,r.process_id,r.workspace_id,r.process_name,r.process_version,r.status,r.current_node_id,r.current_node_label,r.current_node_type,r.current_assignee,r.nodes,r.edges,r.due_at,r.started_by,u.name,r.started_at,r.updated_at,r.completed_at,wm.role FROM process_runs r JOIN workspace_members wm ON wm.workspace_id=r.workspace_id AND wm.user_id=$1 JOIN users u ON u.id=r.started_by`

func (s *Service) List(ctx context.Context, userID, workspaceID, status string) ([]domain.ProcessRun, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM workspace_members WHERE workspace_id=$1 AND user_id=$2)`, workspaceID, userID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	query := runSelect + ` WHERE r.workspace_id=$2`
	args := []any{userID, workspaceID}
	if status != "" {
		query += ` AND r.status=$3`
		args = append(args, status)
	}
	query += ` ORDER BY CASE WHEN r.status='active' THEN 0 ELSE 1 END,r.due_at NULLS LAST,r.updated_at DESC LIMIT 100`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.ProcessRun{}
	for rows.Next() {
		run, _, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		run.Nodes, run.Edges = nil, nil
		items = append(items, run)
	}
	return items, rows.Err()
}

func (s *Service) getEvents(ctx context.Context, runID string) ([]domain.RunEvent, error) {
	rows, err := s.pool.Query(ctx, `SELECT e.id,e.run_id,e.event_type,e.node_id,e.node_label,e.branch,e.note,e.actor_id,u.name,e.created_at FROM process_run_events e JOIN users u ON u.id=e.actor_id WHERE e.run_id=$1 ORDER BY e.created_at,e.id`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.RunEvent{}
	for rows.Next() {
		var event domain.RunEvent
		if err := rows.Scan(&event.ID, &event.RunID, &event.EventType, &event.NodeID, &event.NodeLabel, &event.Branch, &event.Note, &event.ActorID, &event.ActorName, &event.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, event)
	}
	return items, rows.Err()
}

func (s *Service) Get(ctx context.Context, userID, id string) (domain.ProcessRun, error) {
	run, _, err := scanRun(s.pool.QueryRow(ctx, runSelect+` WHERE r.id=$2`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return run, ErrNotFound
	}
	if err != nil {
		return run, err
	}
	run.Events, err = s.getEvents(ctx, run.ID)
	return run, err
}

func (s *Service) Advance(ctx context.Context, userID, id, branch, note string) (domain.ProcessRun, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.ProcessRun{}, err
	}
	defer tx.Rollback(ctx)
	run, role, err := scanRun(tx.QueryRow(ctx, runSelect+` WHERE r.id=$2 FOR UPDATE OF r`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return run, ErrNotFound
	}
	if err != nil {
		return run, err
	}
	if !canWrite(role) {
		return run, ErrForbidden
	}
	if run.Status != "active" {
		return run, ErrInvalidTransition
	}
	workflow, err := parseGraph(run.Nodes, run.Edges)
	if err != nil {
		return run, err
	}
	current, ok := workflow.nodes[run.CurrentNodeID]
	if !ok || current.Type == "end" {
		return run, ErrInvalidTransition
	}
	if current.Type == "condition" && branch != "yes" && branch != "no" {
		return run, ErrInvalidTransition
	}
	if current.Type != "condition" && branch != "" {
		return run, ErrInvalidTransition
	}
	var nextID string
	for _, edge := range workflow.outgoing[current.ID] {
		if current.Type != "condition" || edge.SourceHandle == branch {
			nextID = edge.Target
			break
		}
	}
	next, ok := workflow.nodes[nextID]
	if !ok {
		return run, ErrInvalidTransition
	}
	_, err = tx.Exec(ctx, `INSERT INTO process_run_events(run_id,event_type,node_id,node_label,branch,note,actor_id) VALUES($1,'step_completed',$2,$3,$4,$5,$6)`, run.ID, current.ID, current.Data.Label, nullable(branch), strings.TrimSpace(note), userID)
	if err != nil {
		return run, err
	}
	completed := next.Type == "end"
	err = tx.QueryRow(ctx, `UPDATE process_runs SET current_node_id=$1,current_node_label=$2,current_node_type=$3,current_assignee=$4,status=CASE WHEN $5 THEN 'completed'::process_run_status ELSE status END,completed_at=CASE WHEN $5 THEN now() ELSE NULL END,updated_at=now() WHERE id=$6 RETURNING status,updated_at,completed_at`, next.ID, next.Data.Label, next.Type, next.Data.Assignee, completed, run.ID).Scan(&run.Status, &run.UpdatedAt, &run.CompletedAt)
	if err != nil {
		return run, err
	}
	if completed {
		if _, err = tx.Exec(ctx, `INSERT INTO process_run_events(run_id,event_type,node_id,node_label,actor_id) VALUES($1,'completed',$2,$3,$4)`, run.ID, next.ID, next.Data.Label, userID); err != nil {
			return run, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return run, err
	}
	run.CurrentNodeID, run.CurrentNodeLabel, run.CurrentNodeType, run.CurrentAssignee = next.ID, next.Data.Label, next.Type, next.Data.Assignee
	run.Events, err = s.getEvents(ctx, run.ID)
	return run, err
}

func (s *Service) Cancel(ctx context.Context, userID, id, note string) (domain.ProcessRun, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.ProcessRun{}, err
	}
	defer tx.Rollback(ctx)
	run, role, err := scanRun(tx.QueryRow(ctx, runSelect+` WHERE r.id=$2 FOR UPDATE OF r`, userID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return run, ErrNotFound
	}
	if err != nil {
		return run, err
	}
	if !canWrite(role) {
		return run, ErrForbidden
	}
	if run.Status != "active" {
		return run, ErrInvalidTransition
	}
	if _, err = tx.Exec(ctx, `UPDATE process_runs SET status='cancelled',updated_at=now(),completed_at=now() WHERE id=$1`, run.ID); err != nil {
		return run, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO process_run_events(run_id,event_type,node_id,node_label,note,actor_id) VALUES($1,'cancelled',$2,$3,$4,$5)`, run.ID, run.CurrentNodeID, run.CurrentNodeLabel, strings.TrimSpace(note), userID); err != nil {
		return run, err
	}
	if err = tx.Commit(ctx); err != nil {
		return run, err
	}
	run.Status = "cancelled"
	now := time.Now().UTC()
	run.UpdatedAt, run.CompletedAt = now, &now
	run.Events, err = s.getEvents(ctx, run.ID)
	return run, err
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
