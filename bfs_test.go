package main

import (
	"math/rand/v2"
	"testing"
)

func runBFS(t *testing.T, g *Graph, root int, ord Order, seed uint64) ([]*BFSNode, Stats) {
	t.Helper()
	nodeNames = g.Names
	nodes := make([]*BFSNode, g.N())
	procs := make([]Process, g.N())
	for id := range g.N() {
		nodes[id] = NewBFSNode(id, g.Adj[id])
		procs[id] = nodes[id]
	}
	st := NewNetwork(g, procs, ord, rand.New(rand.NewPCG(seed, 1))).Run(root, 10_000_000)
	if st.HitLimit {
		t.Fatalf("przekroczono limit kroków")
	}
	return nodes, st
}

func TestExampleFromSlides(t *testing.T) {
	Verbose = false
	g, _ := GenerateGraph("example", 0, 0, nil)
	nodes, st := runBFS(t, g, 0, OrderFIFO, 0)
	if errs := Verify(g, 0, nodes, st); len(errs) > 0 {
		t.Fatal(errs)
	}
	if st.Messages != 24 {
		t.Errorf("wiadomości: %d, oczekiwano 24", st.Messages)
	}
	if it := nodes[0].Iterations(); it != 3 {
		t.Errorf("iteracje: %d, oczekiwano 3", it)
	}
	want := map[string]int{"A": 0, "B": 1, "C": 1, "D": 2, "E": 3}
	for name, lv := range want {
		id, _ := g.IDOf(name)
		if nodes[id].Level() != lv {
			t.Errorf("%s: poziom %d, oczekiwano %d", name, nodes[id].Level(), lv)
		}
	}
}

func TestManyGraphs(t *testing.T) {
	Verbose = false
	rng := rand.New(rand.NewPCG(7, 7))
	kinds := []string{"path", "cycle", "star", "grid", "complete", "random"}
	for _, kind := range kinds {
		for _, n := range []int{1, 2, 3, 7, 20, 40} {
			for range 8 {
				g, err := GenerateGraph(kind, n, 0.15, rng)
				if err != nil {
					t.Fatal(err)
				}
				root := rng.IntN(n)
				for seed := range uint64(10) {
					ord := OrderRandom
					if seed == 0 {
						ord = OrderFIFO
					}
					nodes, st := runBFS(t, g, root, ord, seed)
					if errs := Verify(g, root, nodes, st); len(errs) > 0 {
						t.Fatalf("%s n=%d root=%d %v seed=%d: %v", kind, n, root, ord, seed, errs)
					}
				}
			}
		}
	}
}

func TestPathWorstCase(t *testing.T) {
	Verbose = false
	for _, n := range []int{2, 5, 10, 30} {
		g, _ := GenerateGraph("path", n, 0, nil)
		nodes, st := runBFS(t, g, 0, OrderFIFO, 0)
		if errs := Verify(g, 0, nodes, st); len(errs) > 0 {
			t.Fatal(errs)
		}
		if st.Messages != n*(n-1) {
			t.Errorf("n=%d: %d wiadomości, oczekiwano %d", n, st.Messages, n*(n-1))
		}
	}
}

// trojkat: ograniczenie z artykułu jest za mal, algorytm wysyla 12 wiadomosci
func TestTrianglePaperBound(t *testing.T) {
	Verbose = false
	g, _ := GenerateGraph("cycle", 3, 0, nil)
	nodes, st := runBFS(t, g, 0, OrderFIFO, 0)
	if errs := Verify(g, 0, nodes, st); len(errs) > 0 {
		t.Fatal(errs)
	}
	if st.Messages != 12 || PaperBound(g) != 10 || MessageBound(g) < 12 {
		t.Errorf("wiadomości %d, z artykułu %d, poprawione %d", st.Messages, PaperBound(g), MessageBound(g))
	}
}

func TestRaceChangesTreeNotLevels(t *testing.T) {
	Verbose = false
	g, _ := GenerateGraph("example", 0, 0, nil)
	d, _ := g.IDOf("D")
	parents := map[string]bool{}
	for seed := range uint64(50) {
		nodes, st := runBFS(t, g, 0, OrderRandom, seed)
		if errs := Verify(g, 0, nodes, st); len(errs) > 0 {
			t.Fatalf("seed=%d: %v", seed, errs)
		}
		parents[nodeName(nodes[d].Parent())] = true
	}
	if !parents["B"] || !parents["C"] {
		t.Errorf("rodzice D w 50 przebiegach: %v, oczekiwano B i C", parents)
	}
}
