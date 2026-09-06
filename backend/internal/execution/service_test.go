package execution

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseGraphAcceptsExecutableWorkflow(t *testing.T) {
	nodes := json.RawMessage(`[
		{"id":"start","type":"start","data":{"label":"Start"}},
		{"id":"choice","type":"condition","data":{"label":"Approved?"}},
		{"id":"yes-end","type":"end","data":{"label":"Approved"}},
		{"id":"no-end","type":"end","data":{"label":"Rejected"}}
	]`)
	edges := json.RawMessage(`[
		{"source":"start","target":"choice"},
		{"source":"choice","target":"yes-end","sourceHandle":"yes"},
		{"source":"choice","target":"no-end","sourceHandle":"no"}
	]`)

	graph, err := parseGraph(nodes, edges)
	if err != nil {
		t.Fatalf("parseGraph returned error: %v", err)
	}
	if graph.start.ID != "start" || len(graph.nodes) != 4 {
		t.Fatalf("unexpected graph: start=%q nodes=%d", graph.start.ID, len(graph.nodes))
	}
}

func TestParseGraphRejectsConditionWithoutBothBranches(t *testing.T) {
	nodes := json.RawMessage(`[
		{"id":"start","type":"start","data":{"label":"Start"}},
		{"id":"choice","type":"condition","data":{"label":"Approved?"}},
		{"id":"end","type":"end","data":{"label":"End"}}
	]`)
	edges := json.RawMessage(`[
		{"source":"start","target":"choice"},
		{"source":"choice","target":"end","sourceHandle":"yes"}
	]`)

	_, err := parseGraph(nodes, edges)
	if !errors.Is(err, ErrInvalidWorkflow) {
		t.Fatalf("expected ErrInvalidWorkflow, got %v", err)
	}
}

func TestParseGraphRejectsUnreachableStep(t *testing.T) {
	nodes := json.RawMessage(`[
		{"id":"start","type":"start","data":{"label":"Start"}},
		{"id":"end","type":"end","data":{"label":"End"}},
		{"id":"orphan","type":"task","data":{"label":"Orphan"}}
	]`)
	edges := json.RawMessage(`[
		{"source":"start","target":"end"},
		{"source":"orphan","target":"end"}
	]`)

	_, err := parseGraph(nodes, edges)
	if !errors.Is(err, ErrInvalidWorkflow) {
		t.Fatalf("expected ErrInvalidWorkflow, got %v", err)
	}
}
