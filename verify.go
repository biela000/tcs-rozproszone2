package main

import "fmt"

func Verify(g *Graph, root int, nodes []*BFSNode, st Stats) []string {
	var errs []string
	bad := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }

	dist := g.Distances(root)
	if !nodes[root].Completed() {
		bad("korzeń %s nie ogłosił COMPLETED", nodeName(root))
	}
	if nodes[root].Parent() != root {
		bad("korzeń %s nie jest swoim rodzicem", nodeName(root))
	}
	for v, nd := range nodes {
		if !nd.Labeled() {
			bad("%s nie został oznaczony", nodeName(v))
			continue
		}
		if nd.Level() != dist[v] {
			bad("%s: poziom %d, a odległość od korzenia to %d", nodeName(v), nd.Level(), dist[v])
		}
		if v != root {
			p := nd.Parent()
			if !g.HasEdge(v, p) {
				bad("%s: rodzic %s nie jest sąsiadem", nodeName(v), nodeName(p))
			} else {
				if nodes[p].Level() != nd.Level()-1 {
					bad("%s: rodzic %s ma poziom %d", nodeName(v), nodeName(p), nodes[p].Level())
				}
				found := false
				for _, c := range nodes[p].Children() {
					found = found || c == v
				}
				if !found {
					bad("%s nie jest na liście dzieci swojego rodzica %s", nodeName(v), nodeName(p))
				}
			}
		}
		for _, c := range nd.Children() {
			if nodes[c].Parent() != v {
				bad("%s ma dziecko %s, którego rodzicem jest %s", nodeName(v), nodeName(c), nodeName(nodes[c].Parent()))
			}
		}
	}

	// D
	if st.InFlightAtDone != 0 || st.AfterDone != 0 {
		bad("po COMPLETED w drodze było %d wiadomości, dostarczono jeszcze %d", st.InFlightAtDone, st.AfterDone)
	}

	// twierdzenie
	for u := range g.N() {
		for _, v := range g.Adj[u] {
			if u > v || nodes[u].Parent() == v || nodes[v].Parent() == u {
				continue
			}
			if c := st.PerEdge[[2]int{u, v}]; c != 4 {
				bad("krawędź spoza drzewa %s-%s: %d wiadomości zamiast 4", nodeName(u), nodeName(v), c)
			}
		}
	}

	// ograniczenie z poprawka
	if b := MessageBound(g); st.Messages > b {
		bad("wiadomości %d > ograniczenie %d", st.Messages, b)
	}
	return errs
}

// ograniczenie z artykulu (brakujace)
func PaperBound(g *Graph) int {
	n := g.N()
	return n*(n-1) + 4*(g.Edges()-(n-1))
}

// poprawione
func MessageBound(g *Graph) int {
	return PaperBound(g) + 2*(g.N()-1)
}
