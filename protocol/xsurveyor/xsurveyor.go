// Copyright 2019 The Mangos Authors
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

// Package xsurveyor implements the SURVEYOR protocol. This sends messages
// out to RESPONDENT partners, and receives their responses.
package xsurveyor

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// Protocol identity information.
const (
	Self     = protocol.ProtoSurveyor
	Peer     = protocol.ProtoRespondent
	SelfName = "surveyor"
	PeerName = "respondent"
)

type pipe struct {
	p      protocol.Pipe
	s      *socket
	closeQ chan struct{}
	sendQ  chan *protocol.Message
}

type socket struct {
	closed     bool
	pipes      map[uint32]*pipe
	recvQLen   int
	sendQLen   int
	recvExpire time.Duration
	recvQ      chan *protocol.Message
	closeQ     chan struct{}
	sizeQ      chan struct{}
	sync.Mutex
}

var (
	nilQ <-chan time.Time
)

const defaultQLen = 128

func (s *socket) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

// This could benefit from optimization to avoid useless duplicates.

func (s *socket) RecvMsg() (*protocol.Message, error) {
	_ = "STUB: not implemented"
	// For now this uses a simple unified queue for the entire
	// socket.  Later we can look at moving this to priority queues
	// based on socket pipes.
	return nil, nil
}

func (s *socket) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Messages in the old channel "leak", but should be
// picked up by garbage collection.  This is not
// a big deal for us.

func (s *socket) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (*socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (p *pipe) sender() { _ = "STUB: not implemented"; return }

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

func (p *pipe) close() {
	_ = "STUB: not implemented"

	// NewProtocol returns a new protocol implementation.
	return
}

func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// NewSocket allocates a new Socket using the RESPONDENT protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
