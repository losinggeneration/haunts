package yed_test

import (
	"testing"

	yed "github.com/MobRulesGames/haunts/yedparse"
)

func expect[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func parseGraph(t *testing.T) *yed.Graph {
	t.Helper()
	doc, err := yed.ParseFromFile("state.xgml")
	if err != nil {
		t.Fatalf("ParseFromFile() error = %v, want nil", err)
	}
	return &doc.Graph
}

func TestParseFromFile(t *testing.T) {
	t.Run("Nodes have the proper Ids", func(t *testing.T) {
		graph := parseGraph(t)
		for i := range graph.NumNodes() {
			expect(t, "Id()", graph.Node(i).Id(), i)
		}
	})

	t.Run("Edges have the proper colors", func(t *testing.T) {
		graph := parseGraph(t)
		redCount, greenCount := 0, 0
		for i := range graph.NumEdges() {
			r, g, _, _ := graph.Edge(i).RGBA()
			if r == 255 {
				redCount++
			}
			if g == 255 {
				greenCount++
			}
			if r == 255 && g == 255 {
				t.Fatalf("edge %d has both R and G set to 255", i)
			}
		}
		expect(t, "red edges", redCount, 2)
		expect(t, "green edges", greenCount, 2)
	})

	t.Run("Nodes and edges are hooked up properly", func(t *testing.T) {
		graph := parseGraph(t)
		found := false
		for i := range graph.NumNodes() {
			node := graph.Node(i)
			if node.Label() != "option 1" {
				continue
			}
			found = true
			expect(t, "option 1 NumInputs()", node.NumInputs(), 1)
			if got, want := node.NumOutputs(), 2; got != want {
				t.Fatalf("option 1 NumOutputs() = %d, want %d", got, want)
			}
			for j := range node.NumOutputs() {
				edge := node.Output(j)
				switch edge.Line(0) {
				case "Edge Foo":
					expect(t, "Edge Foo tag1", edge.Tag("tag1"), "monkey")
					expect(t, "Edge Foo tag2", edge.Tag("tag2"), "chimp")
					expect(t, "Edge Foo destination", edge.Dst().Label(), "option 3")
				case "Edge Bar":
					expect(t, "Edge Bar tag3", edge.Tag("tag3"), "walrus")
					expect(t, "Edge Bar destination", edge.Dst().Label(), "option 4")
				default:
					t.Fatalf("option 1 output = %q, want %q or %q", edge.Line(0), "Edge Foo", "Edge Bar")
				}
			}
		}
		expect(t, "found option 1", found, true)
	})

	t.Run("Groups are set up properly", func(t *testing.T) {
		graph := parseGraph(t)
		for i := range graph.NumNodes() {
			group := graph.Node(i).Group()
			if group == nil || group.NumLines() == 0 || group.Line(0) != "nubcake" {
				continue
			}
			if got, want := group.NumChildren(), 2; got != want {
				t.Fatalf("nubcake NumChildren() = %d, want %d", got, want)
			}
			childCounts := make(map[string]int)
			for j := range group.NumChildren() {
				child := group.Child(j)
				label := child.Label()
				switch label {
				case "option 3", "option 4":
					childCounts[label]++
					expect(t, label+" NumGroupInputs()", child.NumGroupInputs(), 3)
					expect(t, label+" GroupInput(1) destination", child.GroupInput(1).Dst().Line(0), "nubcake")
					expect(t, label+" GroupInput(2) destination", child.GroupInput(2).Dst().Line(0), "bigger")
					expect(t, label+" NumGroupOutputs()", child.NumGroupOutputs(), 2)
				default:
					t.Fatalf("nubcake child = %q, want %q or %q", label, "option 3", "option 4")
				}
			}
			expect(t, "option 3 children", childCounts["option 3"], 1)
			expect(t, "option 4 children", childCounts["option 4"], 1)

			expect(t, "nubcake NumInputs()", group.NumInputs(), 1)
			if got, want := group.NumOutputs(), 2; got != want {
				t.Fatalf("nubcake NumOutputs() = %d, want %d", got, want)
			}
			expect(t, "nubcake Output(0) destination", group.Output(0).Dst().Label(), "choice")

			parent := group.Group()
			if parent == nil {
				t.Fatalf("nubcake Group() = nil, want a parent group")
			}
			expect(t, "parent Line(0)", parent.Line(0), "bigger")
			expect(t, "parent tag4", parent.Tag("tag4"), "tiger")
			expect(t, "parent NumChildren()", parent.NumChildren(), 3)
		}
	})

	t.Run("Option 4 exists", func(t *testing.T) {
		graph := parseGraph(t)
		for i := range graph.NumNodes() {
			if graph.Node(i).Label() == "option 4" {
				return
			}
		}
		t.Fatalf("no node labeled %q", "option 4")
	})
}
