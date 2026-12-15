package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

type Graph struct {
	Names []string
	Adj   [][]int
}

var nodeNames []string

func nodeName(id int) string {
	if id < 0 {
		return "env"
	}
	if id < len(nodeNames) {
		return nodeNames[id]
	}
	return strconv.Itoa(id)
}

func (g *Graph) N() int { return len(g.Adj) }

func (g *Graph) Edges() int {
	m := 0
	for _, a := range g.Adj {
		m += len(a)
	}
	return m / 2
}

func (g *Graph) HasEdge(u, v int) bool { return slices.Contains(g.Adj[u], v) }

func (g *Graph) addEdge(u, v int) {
	if u == v || g.HasEdge(u, v) {
		return
	}
	g.Adj[u] = append(g.Adj[u], v)
	g.Adj[v] = append(g.Adj[v], u)
}

func newGraph(n int) *Graph {
	g := &Graph{Names: make([]string, n), Adj: make([][]int, n)}
	for i := range n {
		g.Names[i] = strconv.Itoa(i)
	}
	return g
}

func (g *Graph) IDOf(name string) (int, bool) {
	i := slices.Index(g.Names, name)
	return i, i >= 0
}

func (g *Graph) Distances(root int) []int {
	dist := make([]int, g.N())
	for i := range dist {
		dist[i] = -1
	}
	dist[root] = 0
	q := []int{root}
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		for _, v := range g.Adj[u] {
			if dist[v] < 0 {
				dist[v] = dist[u] + 1
				q = append(q, v)
			}
		}
	}
	return dist
}

func (g *Graph) Connected() bool {
	if g.N() == 0 {
		return false
	}
	return !slices.Contains(g.Distances(0), -1)
}

func ReadGraph(r io.Reader) (*Graph, error) {
	g := &Graph{}
	id := func(name string) int {
		if i, ok := g.IDOf(name); ok {
			return i
		}
		g.Names = append(g.Names, name)
		g.Adj = append(g.Adj, nil)
		return len(g.Names) - 1
	}
	sc := bufio.NewScanner(r)
	for ln := 1; sc.Scan(); ln++ {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		switch len(f) {
		case 0:
		case 1:
			id(f[0])
		case 2:
			if f[0] == f[1] {
				return nil, fmt.Errorf("linia %d: pętla %s-%s", ln, f[0], f[1])
			}
			g.addEdge(id(f[0]), id(f[1]))
		default:
			return nil, fmt.Errorf("linia %d: oczekiwano \"u v\"", ln)
		}
	}
	return g, sc.Err()
}

func GenerateGraph(kind string, n int, p float64, rng *rand.Rand) (*Graph, error) {
	switch kind {
	case "example":
		g, _ := ReadGraph(strings.NewReader("A B\nA C\nB C\nB D\nC D\nD E\n"))
		return g, nil
	}
	if n < 1 {
		return nil, fmt.Errorf("n musi być >= 1")
	}
	g := newGraph(n)
	switch kind {
	case "path":
		for i := 1; i < n; i++ {
			g.addEdge(i-1, i)
		}
	case "cycle":
		for i := 1; i < n; i++ {
			g.addEdge(i-1, i)
		}
		if n > 2 {
			g.addEdge(n-1, 0)
		}
	case "star":
		for i := 1; i < n; i++ {
			g.addEdge(0, i)
		}
	case "complete":
		for i := range n {
			for j := i + 1; j < n; j++ {
				g.addEdge(i, j)
			}
		}
	case "grid":
		cols := int(math.Ceil(math.Sqrt(float64(n))))
		for i := range n {
			if i%cols != 0 {
				g.addEdge(i-1, i)
			}
			if i >= cols {
				g.addEdge(i-cols, i)
			}
		}
	case "random":
		perm := rng.Perm(n)
		for i := 1; i < n; i++ {
			g.addEdge(perm[i], perm[rng.IntN(i)])
		}
		for i := range n {
			for j := i + 1; j < n; j++ {
				if rng.Float64() < p {
					g.addEdge(i, j)
				}
			}
		}
	default:
		return nil, fmt.Errorf("nieznany typ grafu %q", kind)
	}
	for _, a := range g.Adj {
		slices.Sort(a)
	}
	return g, nil
}
