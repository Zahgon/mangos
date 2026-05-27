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

// Package surveyor implements the SURVEYOR protocol. This sends messages
// out to RESPONDENT partners, and receives their responses.
package surveyor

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

const defaultSurveyTime = time.Second

type pipe struct {
	s      *socket
	p      protocol.Pipe
	closeQ chan struct{}
	sendQ  chan *protocol.Message
}

type survey struct {
	timer  *time.Timer
	recvQ  chan *protocol.Message
	active bool
	id     uint32
	ctx    *context
	sock   *socket
	err    error
	once   sync.Once
}

type context struct {
	s          *socket
	closed     bool
	closeQ     chan struct{}
	recvQLen   int
	recvExpire time.Duration
	survExpire time.Duration
	surv       *survey
}

type socket struct {
	master   *context              // default context
	ctxs     map[*context]struct{} // all contexts
	surveys  map[uint32]*survey    // contexts by survey ID
	pipes    map[uint32]*pipe      // all pipes by pipe ID
	nextID   uint32                // next survey ID
	closed   bool                  // true if closed
	sendQLen int                   // send Q depth
	sync.Mutex
}

var (
	nilQ <-chan time.Time
)

const defaultQLen = 128

func (s *survey) cancel(err error) { _ = "STUB: not implemented"; return }

// Don't close this until after we have removed it from
// the list of pending surveys, to prevent the receiver
// from trying to write to a closed channel.

func (s *survey) start(qLen int, expire time.Duration) {
	_ = "STUB: not implemented"
	// NB: Called with the socket lock held
	return
}

func (c *context) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

// Best-effort broadcast on all pipes

func (c *context) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

// Sometimes the recvQ can get closed ahead of
// the closeQ, but the closeQ takes precedence.

func (c *context) close() { _ = "STUB: not implemented"; return }

func (c *context) Close() error { _ = "STUB: not implemented"; return nil }

func (c *context) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// this will only affect new surveys

func (c *context) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *pipe) close() { _ = "STUB: not implemented"; return }

func (p *pipe) sender() { _ = "STUB: not implemented"; return }

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (s *socket) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (s *socket) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) SetOption(option string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (*socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

// NewProtocol returns a new protocol implementation.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// quasi-random

// NewSocket allocates a new Socket using the RESPONDENT protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
