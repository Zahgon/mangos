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

// Package respondent implements the RESPONDENT protocol, which is the
// response side of the survey pattern.
package respondent

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// Protocol identity information.
const (
	Self     = protocol.ProtoRespondent
	Peer     = protocol.ProtoSurveyor
	SelfName = "respondent"
	PeerName = "surveyor"
)

type msg struct {
	m *protocol.Message
	p *pipe
}

type pipe struct {
	s      *socket
	p      protocol.Pipe
	sendQ  chan *protocol.Message
	closeQ chan struct{}
}

type socket struct {
	closed   bool
	ttl      int
	sendQLen int
	recvQLen int
	sizeQ    chan struct{}
	recvQ    chan msg
	contexts map[*context]struct{}
	defCtx   *context
	closeQ   chan struct{}

	sync.Mutex
}

type context struct {
	s          *socket
	closed     bool
	recvExpire time.Duration
	sendExpire time.Duration
	bestEffort bool
	recvPipe   *pipe
	backtrace  []byte
	closeQ     chan struct{}
}

const defaultQLen = 128

// closedQ represents a non-blocking time channel.
var closedQ <-chan time.Time

// nilQ represents a nil time channel (blocks forever)
var nilQ <-chan time.Time

func init() {
	tq := make(chan time.Time)
	closedQ = tq
	close(tq)
}

func (c *context) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *context) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

// Pipe closed, so no way to get it to the recipient.
// Just discard the message.

func (c *context) close() { _ = "STUB: not implemented"; return }

func (c *context) Close() error { _ = "STUB: not implemented"; return nil }

func (c *context) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *context) SetOption(name string, v interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

// Move backtrace from body to header.

// ErrTooManyHops

// ErrGarbled

// Check for high order bit set (0x80000000, big endian)

// Protocol error from partner, discard and
// close the pipe.

func (p *pipe) sender() { _ = "STUB: not implemented"; return }

func (p *pipe) close() { _ = "STUB: not implemented"; return }

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (*socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

func (s *socket) SetOption(name string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// Close the sizeQ to let anyone watching know that
// they should re-examine the recvQ.

func (s *socket) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (s *socket) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

// NewProtocol allocates a protocol state for the RESPONDENT protocol.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// NewSocket allocates a new Socket using the REP protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
