package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strings"
	"time"
)

func main() {
	graphFile := flag.String("graph", "", "plik z listą krawędzi \"u v\" (nadpisuje -gen)")
	gen := flag.String("gen", "example", "generowany graf: example | path | cycle | star | grid | complete | random")
	n := flag.Int("n", 10, "liczba wierzchołków dla -gen (poza example)")
	p := flag.Float64("p", 0.2, "-gen random: prawdopodobieństwo dodatkowej krawędzi")
	rootName := flag.String("root", "", "nazwa korzenia (domyślnie pierwszy wierzchołek)")
	order := flag.String("order", "random", "kolejność dostarczania: random (losowe łącze) | fifo (najstarsza wiadomość)")
	seed := flag.Uint64("seed", 0, "ziarno losowości: kolejność i -gen random (0 = losowe)")
	delay := flag.Duration("delay", 0, "opóźnienie między uruchomieniami węzłów, np. 500ms")
	verbose := flag.Bool("v", true, "logi kroków i wiadomości (dla dużych grafów użyj -v=false)")
	maxSteps := flag.Int("maxsteps", 10_000_000, "limit kroków symulacji")
	flag.Parse()

	log.SetFlags(log.Lmicroseconds)
	Verbose = *verbose
	StepDelay = *delay
	if *seed == 0 {
		*seed = uint64(time.Now().UnixNano())
	}
	rng := rand.New(rand.NewPCG(*seed, 0))

	var g *Graph
	var err error
	if *graphFile != "" {
		f, ferr := os.Open(*graphFile)
		if ferr != nil {
			fail("nie mogę otworzyć grafu: %v", ferr)
		}
		g, err = ReadGraph(f)
		f.Close()
	} else {
		g, err = GenerateGraph(*gen, *n, *p, rng)
	}
	if err != nil {
		fail("błąd grafu: %v", err)
	}
	if g.N() == 0 {
		fail("graf jest pusty")
	}
	if !g.Connected() {
		fail("graf musi być spójny")
	}
	nodeNames = g.Names

	root := 0
	if *rootName != "" {
		r, ok := g.IDOf(*rootName)
		if !ok {
			fail("nie ma wierzchołka %q", *rootName)
		}
		root = r
	}

	nodes := make([]*BFSNode, g.N())
	procs := make([]Process, g.N())
	for id := range g.N() {
		nodes[id] = NewBFSNode(id, g.Adj[id])
		procs[id] = nodes[id]
	}

	printGraph(g, root)
	var ord Order
	switch *order {
	case "random":
		ord = OrderRandom
	case "fifo":
		ord = OrderFIFO
	default:
		fail("nieznana kolejność %q (random | fifo)", *order)
	}
	net := NewNetwork(g, procs, ord, rand.New(rand.NewPCG(*seed, 1)))
	st := net.Run(root, *maxSteps)
	printSummary(g, root, *seed, ord, st, nodes)
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(2)
}

func printGraph(g *Graph, root int) {
	fmt.Printf("graf: %d wierzchołków, %d krawędzi, korzeń %s\n", g.N(), g.Edges(), nodeName(root))
	if g.N() <= 30 && Verbose {
		for u := range g.N() {
			var nb []string
			for _, v := range g.Adj[u] {
				nb = append(nb, nodeName(v))
			}
			fmt.Printf("  %s: %s\n", nodeName(u), strings.Join(nb, " "))
		}
	}
	fmt.Println()
}

func printSummary(g *Graph, root int, seed uint64, ord Order, st Stats, nodes []*BFSNode) {
	nv, ne := g.N(), g.Edges()
	depth := 0
	for _, nd := range nodes {
		depth = max(depth, nd.Level())
	}

	fmt.Println()
	fmt.Println("=== Podsumowanie ===")
	fmt.Printf("|V| = %d, |E| = %d, korzeń %s, kolejność = %v, seed = %d\n", nv, ne, nodeName(root), ord, seed)
	fmt.Printf("kroki (dostarczone wiadomości, z INIT): %d", st.Steps)
	if st.HitLimit {
		fmt.Print(" (PRZERWANO: limit kroków)")
	}
	fmt.Println()
	fmt.Printf("iteracje korzenia: %d, głębokość drzewa D = %d\n", nodes[root].Iterations(), depth)
	fmt.Printf("wiadomości: %d\n", st.Messages)
	fmt.Printf("  LABEL %d, ECHO %d (keepon %d, stop %d, end %d)\n",
		st.ByType[Label], st.ByType[Echo], st.ByStatus[KeepOn], st.ByStatus[Stop], st.ByStatus[End])
	fmt.Printf("  ograniczenie z artykułu |V|(|V|-1) + 4(|E|-|E_B|) = %d\n", PaperBound(g))
	fmt.Printf("  ograniczenie poprawione (+ 2(|V|-1) za ostatnią iterację) = %d\n", MessageBound(g))
	fmt.Printf("czas (najdłuższy łańcuch przyczynowy): %d", st.Time)
	if ord == OrderFIFO {
		fmt.Printf(" = czas przy równych opóźnieniach; ograniczenie (D+1)(D+2) = %d", (depth+1)*(depth+2))
	}
	fmt.Println()

	if nv <= 30 {
		fmt.Println("drzewo BFS:")
		for _, nd := range nodes {
			fmt.Println("  ", nd)
		}
	}

	if errs := Verify(g, root, nodes, st); len(errs) > 0 {
		fmt.Println("BŁĄD: wynik niezgodny ze specyfikacją:")
		for _, e := range errs {
			fmt.Println("  -", e)
		}
		os.Exit(1)
	}
	fmt.Println("OK: zbiory Child tworzą drzewo BFS (poziomy = odległości), po COMPLETED nic nie było w drodze,")
	fmt.Println("    każda krawędź spoza drzewa przeniosła dokładnie 4 wiadomości")
}
