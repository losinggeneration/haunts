// Package algorithm holds the graph searches and slice helpers the game uses
// for pathing and draw ordering.
package algorithm

import (
	"container/heap"
	"slices"
)

// Graph is a weighted graph whose vertices are 0..NumVertex()-1.
type Graph interface {
	NumVertex() int
	Adjacent(int) ([]int, []float64)
}

type dNode struct {
	v      int // current vertex
	p      int // previous vertex (for extracting path)
	weight float64

	// Every node is pushed with a unique, increasing count so that ties in
	// weight are broken by insertion order, which keeps paths deterministic.
	count int
}

type dArray []dNode

func (da dArray) Len() int      { return len(da) }
func (da dArray) Swap(i, j int) { da[i], da[j] = da[j], da[i] }
func (da dArray) Less(i, j int) bool {
	if da[i].weight != da[j].weight {
		return da[i].weight < da[j].weight
	}
	return da[i].count < da[j].count
}
func (da *dArray) Push(x any) { *da = append(*da, x.(dNode)) }
func (da *dArray) Pop() any {
	val := (*da)[len(*da)-1]
	*da = (*da)[:len(*da)-1]
	return val
}

// ReachableDestinations returns, sorted, the vertices in dst that can be
// reached from any vertex in src.
func ReachableDestinations(g Graph, src []int, dst []int) []int {
	cur := slices.Clone(src)
	used := make([]bool, g.NumVertex())
	target := make(map[int]bool, len(dst))
	for _, d := range dst {
		target[d] = true
	}
	var reachable []int
	for len(cur) > 0 && len(target) > 0 {
		v := cur[0]
		cur = cur[1:]
		if used[v] {
			continue
		}
		used[v] = true
		if target[v] {
			reachable = append(reachable, v)
			delete(target, v)
		}
		adj, _ := g.Adjacent(v)
		for _, a := range adj {
			if !used[a] {
				cur = append(cur, a)
			}
		}
	}
	slices.Sort(reachable)
	return reachable
}

// ReachableWithinLimit returns, sorted, the vertices whose cheapest path from
// any vertex in src costs at most limit.
func ReachableWithinLimit(g Graph, src []int, limit float64) []int {
	used := make([]bool, g.NumVertex())
	h := make(dArray, len(src))
	for i, s := range src {
		h[i] = dNode{v: s}
	}
	var reachable []int
	for len(h) > 0 {
		cur := heap.Pop(&h).(dNode)
		if used[cur.v] {
			continue
		}
		if cur.weight > limit {
			break
		}
		used[cur.v] = true
		reachable = append(reachable, cur.v)
		adj, weights := g.Adjacent(cur.v)
		for i := range adj {
			heap.Push(&h, dNode{v: adj[i], weight: weights[i] + cur.weight})
		}
	}
	slices.Sort(reachable)
	return reachable
}

// Dijkstra returns the cost and vertices of the cheapest path from any vertex
// in src to any vertex in dst, or -1 and nil if there is no such path.
func Dijkstra(g Graph, src []int, dst []int) (float64, []int) {
	used := make([]bool, g.NumVertex())
	conn := make([]int, g.NumVertex())
	h := make(dArray, len(src))
	for i, s := range src {
		h[i] = dNode{v: s, p: -1}
	}
	target := make(map[int]bool, len(dst))
	for _, d := range dst {
		target[d] = true
	}

	nodeCount := 0
	for len(h) > 0 {
		cur := heap.Pop(&h).(dNode)
		if used[cur.v] {
			continue
		}
		used[cur.v] = true
		conn[cur.v] = cur.p
		if target[cur.v] {
			var path []int
			for c := cur.v; c != -1; c = conn[c] {
				path = append(path, c)
			}
			slices.Reverse(path)
			return cur.weight, path
		}
		adj, weights := g.Adjacent(cur.v)
		for i := range adj {
			heap.Push(&h, dNode{v: adj[i], p: cur.v, weight: weights[i] + cur.weight, count: nodeCount})
			nodeCount++
		}
	}
	return -1, nil
}

// DiGraph is a directed graph whose vertices are 0..NumVertex()-1.
type DiGraph interface {
	NumVertex() int
	Successors(int) []int
}

type topoVisitState int

const (
	topoUnvisited topoVisitState = iota
	topoIn
	topoOut
)

func topoHelper(dag DiGraph, vertex int, state []topoVisitState, ordering *[]int) {
	state[vertex] = topoIn
	for _, succ := range dag.Successors(vertex) {
		if state[succ] == topoUnvisited {
			topoHelper(dag, succ, state, ordering)
		}
		if state[succ] == topoIn {
			// A cycle. Returning without marking topoOut lets the error
			// propagate up to TopoSort.
			return
		}
	}
	*ordering = append(*ordering, vertex)
	state[vertex] = topoOut
}

// TopoSort orders the vertices of an acyclic dag so that no vertex comes
// after one of its successors. It returns nil if dag has a cycle.
func TopoSort(dag DiGraph) []int {
	var ordering []int
	state := make([]topoVisitState, dag.NumVertex())
	for i := range dag.NumVertex() {
		if state[i] == topoUnvisited {
			topoHelper(dag, i, state, &ordering)
		}
		if state[i] == topoIn {
			return nil
		}
	}
	slices.Reverse(ordering)
	return ordering
}
