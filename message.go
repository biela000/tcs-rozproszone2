package main

import "fmt"

type MsgType int

const (
	Init MsgType = iota
	Label
	Echo

	numMsgTypes
)

func (t MsgType) String() string {
	switch t {
	case Init:
		return "INIT"
	case Label:
		return "LABEL"
	case Echo:
		return "ECHO"
	}
	return fmt.Sprintf("MsgType(%d)", int(t))
}

type Status int

const (
	NoStatus Status = iota
	KeepOn
	Stop
	End

	numStatuses
)

func (s Status) String() string {
	return [...]string{"-", "keepon", "stop", "end"}[s]
}

type Message struct {
	Type   MsgType
	From   int
	Level  int
	Status Status
}

func (m Message) String() string {
	switch m.Type {
	case Label:
		return fmt.Sprintf("LABEL(%s, %d)", nodeName(m.From), m.Level)
	case Echo:
		return fmt.Sprintf("ECHO(%s, %v)", nodeName(m.From), m.Status)
	}
	return m.Type.String()
}

type Outgoing struct {
	To  int
	Msg Message
}
