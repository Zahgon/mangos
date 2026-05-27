// Copyright 2021 The Mangos Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use file except in compliance with the License.
// You may obtain a copy of the license at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package xpush implements the raw PUSH protocol.
package xpush

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// Protocol identity information.
const (
	Self     = protocol.ProtoPush
	Peer     = protocol.ProtoPull
	SelfName = "push"
	PeerName = "pull"
)

type pipe struct {
	p      protocol.Pipe
	s      *socket
	closed bool
	sendQ  chan *protocol.Message
	closeQ chan struct{}
}

type socket struct {
	closed      bool
	closeQ      chan struct{}
	sendQ       chan *protocol.Message
	noPeerQ     chan struct{}
	sendExpire  time.Duration
	sendQLen    int
	bestEffort  bool
	failNoPeers bool
	readyQ      []*pipe
	pipes       map[uint32]*pipe
	cv          *sync.Cond
	sync.Mutex
}

var (
	nilQ    <-chan time.Time
	closedQ chan time.Time
)

const defaultQLen = 128

func init() {
	closedQ = make(chan time.Time)
	close(closedQ)
}

// SendMsg implements sending a message.  The message must come with
// its headers already prepared.  This will be at a minimum the request
// ID at the end of the header, plus any leading backtrace information
// coming from a paired REP socket.
func (s *socket) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (s *socket) sender() { _ = "STUB: not implemented"; return }

func (s *socket) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

// We really never expected to receive this.

func (p *pipe) send(m *protocol.Message) { _ = "STUB: not implemented"; return }

func (p *pipe) close() { _ = "STUB: not implemented"; return }

func (s *socket) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (*socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

// NewProtocol returns a new protocol implementation.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// NewSocket allocates a new Socket using the REQ protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
