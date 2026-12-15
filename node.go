package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
)

type BFSNode struct {
	id       int
	neighbor []int

	labeled bool
	parent  int
	level   int
	sendTo  map[int]bool
	child   map[int]bool
	echoed  map[int]bool

	completed  bool
	iterations int
}

func NewBFSNode(id int, neighbors []int) *BFSNode {
	nb := slices.Clone(neighbors)
	slices.Sort(nb)
	return &BFSNode{
		id:       id,
		neighbor: nb,
		parent:   -1,
		level:    -1,
		sendTo:   map[int]bool{},
		child:    map[int]bool{},
		echoed:   map[int]bool{},
	}
}

func (s *BFSNode) HandleMessage(m Message) []Outgoing {
	switch m.Type {
	case Init:
		return s.onInit()
	case Label:
		return s.onLabel(m.From, m.Level)
	case Echo:
		return s.onEcho(m.From, m.Status)
	}
	panic(fmt.Sprintf("węzeł %s: nieznana wiadomość %v", nodeName(s.id), m))
}

func (s *BFSNode) onInit() []Outgoing {
	s.labeled, s.parent, s.level = true, s.id, 0
	s.sendTo = setOf(s.neighbor) // Neighbor - {i}
	s.child = map[int]bool{}
	s.logf("korzeń, poziom 0")

	if len(s.sendTo) == 0 {
		s.complete()
		return nil
	}
	return s.broadcastLabel()
}

func (s *BFSNode) onLabel(k, lev int) []Outgoing {
	if !s.labeled {
		s.labeled, s.parent, s.level = true, k, lev+1
		s.sendTo = setOf(s.neighbor)
		delete(s.sendTo, k) // Neighbor - {k}
		s.child = map[int]bool{}
		s.logf("oznaczony: poziom %d, rodzic %s", s.level, nodeName(k))

		if len(s.sendTo) == 0 {
			return []Outgoing{s.echo(s.parent, End)}
		}
		return []Outgoing{s.echo(s.parent, KeepOn)}
	}

	if s.parent == k {
		return s.broadcastLabel()
	}

	return []Outgoing{s.echo(k, Stop)}
}

func (s *BFSNode) onEcho(k int, status Status) []Outgoing {
	s.echoed[k] = true
	switch status {
	case KeepOn:
		s.child[k] = true
	case Stop:
		delete(s.sendTo, k)
	case End:
		s.child[k] = true
		delete(s.sendTo, k)
	}

	isRoot := s.parent == s.id

	if len(s.sendTo) == 0 {
		if isRoot {
			s.complete()
			return nil
		}
		return []Outgoing{s.echo(s.parent, End)}
	}

	if s.allEchoed() {
		if isRoot {
			return s.broadcastLabel()
		}
		return []Outgoing{s.echo(s.parent, KeepOn)}
	}

	return nil
}

func (s *BFSNode) broadcastLabel() []Outgoing {
	if s.parent == s.id {
		s.iterations++
		s.logf("korzeń rozpoczyna iterację %d", s.iterations)
	}
	var out []Outgoing
	for _, j := range sortedKeys(s.sendTo) {
		out = append(out, Outgoing{To: j, Msg: Message{Type: Label, From: s.id, Level: s.level}})
		s.echoed[j] = false
	}
	return out
}

func (s *BFSNode) allEchoed() bool {
	for j := range s.sendTo {
		if !s.echoed[j] {
			return false
		}
	}
	return true
}

func (s *BFSNode) echo(to int, st Status) Outgoing {
	return Outgoing{To: to, Msg: Message{Type: Echo, From: s.id, Status: st}}
}

func (s *BFSNode) complete() {
	s.completed = true
	s.logf("COMPLETED: drzewo BFS gotowe")
}

func (s *BFSNode) logf(format string, args ...any) {
	if Verbose {
		log.Printf("    [%s] %s", nodeName(s.id), fmt.Sprintf(format, args...))
	}
}

func (s *BFSNode) Labeled() bool   { return s.labeled }
func (s *BFSNode) Parent() int     { return s.parent }
func (s *BFSNode) Level() int      { return s.level }
func (s *BFSNode) Children() []int { return sortedKeys(s.child) }
func (s *BFSNode) Completed() bool { return s.completed }
func (s *BFSNode) Iterations() int { return s.iterations }
func (s *BFSNode) SendTo() []int   { return sortedKeys(s.sendTo) }

func (s *BFSNode) String() string {
	if !s.labeled {
		return fmt.Sprintf("%s: nieoznaczony", nodeName(s.id))
	}
	names := func(xs []int) string {
		var b []string
		for _, x := range xs {
			b = append(b, nodeName(x))
		}
		return "{" + strings.Join(b, ", ") + "}"
	}
	return fmt.Sprintf("%s: poziom %d, rodzic %s, dzieci %s, SendTo %s",
		nodeName(s.id), s.level, nodeName(s.parent), names(s.Children()), names(s.SendTo()))
}

func setOf(xs []int) map[int]bool {
	m := make(map[int]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// sortedKeys daje deterministyczna kolejnosc wysylania (powtarzalnosc dla danego seeda).
func sortedKeys(m map[int]bool) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
