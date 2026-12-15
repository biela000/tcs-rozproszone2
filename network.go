package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"time"
)

var (
	StepDelay time.Duration
	Verbose   bool
)

type Process interface {
	HandleMessage(m Message) []Outgoing
	Completed() bool
}

type Link struct{ From, To int }

type inflight struct {
	msg  Message
	seq  int // kolejnosc wyslania, dla -order fifo
	time int // zegar lamporta
}

type Order int

const (
	OrderRandom Order = iota
	OrderFIFO
)

func (o Order) String() string { return [...]string{"random", "fifo"}[o] }

type result struct {
	from int
	out  []Outgoing
}

type Stats struct {
	Steps          int
	Messages       int
	ByType         [numMsgTypes]int
	ByStatus       [numStatuses]int
	PerEdge        map[[2]int]int
	Time           int
	DoneStep       int
	InFlightAtDone int
	AfterDone      int
	HitLimit       bool
}

type Network struct {
	g       *Graph
	procs   []Process
	deliver []chan Message
	results chan result
	queues  map[Link][]inflight
	active  []Link
	order   Order
	rng     *rand.Rand
	seq     int
	clock   []int
	Stats   Stats
}

func NewNetwork(g *Graph, procs []Process, order Order, rng *rand.Rand) *Network {
	n := g.N()
	net := &Network{
		g:       g,
		procs:   procs,
		deliver: make([]chan Message, n),
		results: make(chan result, 1),
		queues:  map[Link][]inflight{},
		order:   order,
		rng:     rng,
		clock:   make([]int, n),
	}
	for i := range n {
		net.deliver[i] = make(chan Message, 1)
	}
	net.Stats.PerEdge = map[[2]int]int{}
	net.Stats.DoneStep = -1
	return net
}

func (net *Network) runNode(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	p := net.procs[id]
	for m := range net.deliver[id] {
		out := p.HandleMessage(m)
		net.results <- result{from: id, out: out}
	}
}

func (net *Network) send(from, to int, m Message, t int) {
	l := Link{from, to}
	if len(net.queues[l]) == 0 {
		net.active = append(net.active, l)
	}
	net.queues[l] = append(net.queues[l], inflight{msg: m, seq: net.seq, time: t})
	net.seq++
}

func (net *Network) pick() int {
	if net.order == OrderFIFO {
		best := 0
		for i, l := range net.active {
			if net.queues[l][0].seq < net.queues[net.active[best]][0].seq {
				best = i
			}
		}
		return best
	}
	return net.rng.IntN(len(net.active))
}

func (net *Network) receive(i int) (Link, inflight) {
	l := net.active[i]
	head := net.queues[l][0]
	net.queues[l] = net.queues[l][1:]
	if len(net.queues[l]) == 0 {
		net.active = append(net.active[:i], net.active[i+1:]...)
	}
	return l, head
}

func (net *Network) inFlight() int {
	c := 0
	for _, l := range net.active {
		c += len(net.queues[l])
	}
	return c
}

func (net *Network) Run(root int, maxSteps int) Stats {
	var wg sync.WaitGroup
	for id := range net.g.N() {
		wg.Add(1)
		go net.runNode(id, &wg)
	}
	defer func() {
		for _, ch := range net.deliver {
			close(ch)
		}
		wg.Wait()
	}()

	st := &net.Stats
	net.send(-1, root, Message{Type: Init, From: -1}, 0)

	for step := 1; ; step++ {
		if len(net.active) == 0 {
			break
		}
		if step > maxSteps {
			st.HitLimit = true
			break
		}

		l, head := net.receive(net.pick())
		to := l.To

		if Verbose {
			log.Printf("=== krok %d: %s odbiera %v od %s ===", step, nodeName(to), head.msg, nodeName(l.From))
		}
		if st.DoneStep >= 0 {
			st.AfterDone++
		}

		net.clock[to] = max(net.clock[to], head.time)
		st.Time = max(st.Time, head.time)

		net.deliver[to] <- head.msg
		res := <-net.results

		for _, o := range res.out {
			if !net.g.HasEdge(res.from, o.To) {
				panic(fmt.Sprintf("%s wysyła do %s, a to nie jest sąsiad", nodeName(res.from), nodeName(o.To)))
			}
			if Verbose {
				log.Printf("  %s wysłał %v do %s", nodeName(res.from), o.Msg, nodeName(o.To))
			}
			net.send(res.from, o.To, o.Msg, net.clock[res.from]+1)
			st.Messages++
			st.ByType[o.Msg.Type]++
			st.ByStatus[o.Msg.Status]++
			st.PerEdge[[2]int{min(res.from, o.To), max(res.from, o.To)}]++
		}
		st.Steps = step

		if st.DoneStep < 0 && net.procs[root].Completed() {
			st.DoneStep = step
			st.InFlightAtDone = net.inFlight()
			if Verbose {
				log.Printf("=== korzeń %s: COMPLETED (w drodze: %d wiadomości) ===", nodeName(root), st.InFlightAtDone)
			}
		}

		time.Sleep(StepDelay)
	}
	return *st
}
