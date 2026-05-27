// Copyright 2022 The Mangos Authors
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

// Package req implements the REQ protocol, which is the request side of
// the request/response pattern.  (REP is the response.)
package req

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// Protocol identity information.
const (
	Self     = protocol.ProtoReq
	Peer     = protocol.ProtoRep
	SelfName = "req"
	PeerName = "rep"
)

type pipe struct {
	p      protocol.Pipe
	s      *socket
	closed bool
}

type context struct {
	s             *socket
	cond          *sync.Cond
	resendTime    time.Duration     // tunable resend time
	sendExpire    time.Duration     // how long to wait in send
	receiveExpire time.Duration     // how long to wait in receive
	sendTimer     *time.Timer       // send timer
	receiveTimer  *time.Timer       // receive timer
	resendTimer   *time.Timer       // resend timeout
	reqMsg        *protocol.Message // message for transmit
	repMsg        *protocol.Message // received reply
	sendMsg       *protocol.Message // messaging waiting for send
	lastPipe      *pipe             // last pipe used for transmit
	reqID         uint32            // request ID
	receiveWait   bool              // true if a thread is blocked receiving
	bestEffort    bool              // if true, don't block waiting in send
	failNoPeers   bool              // fast fail if no peers present
	queued        bool              // true if we need to send a message
	closed        bool              // true if we are closed
}

type socket struct {
	sync.Mutex
	defCtx   *context              // default context
	contexts map[*context]struct{} // all contexts (set)
	ctxByID  map[uint32]*context   // contexts by request ID
	nextID   uint32                // next request ID
	closed   bool                  // true if we are closed
	sendQ    []*context            // contexts waiting to send
	readyQ   []*pipe               // pipes available for sending
	pipes    map[uint32]*pipe      // all pipes
}

func (s *socket) send() { _ = "STUB: not implemented"; return }

// Schedule retransmission for the future.

func (p *pipe) sendCtx(_ *context, m *protocol.Message) {
	_ = "STUB: not implemented"

	// Send this message.  If an error occurs, we examine the
	// error.  If it is ErrClosed, we don't schedule our self.
	return
}

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

// Since we just received a reply, stick our send at the
// head of the list, since that's a good indication that
// we're ready for another request.

// No matching receiver so just drop it.

func (p *pipe) Close() { _ = "STUB: not implemented"; return }

func (c *context) resendMessage(id uint32) { _ = "STUB: not implemented"; return }

func (c *context) cancelSend() { _ = "STUB: not implemented"; return }

func (c *context) cancel() { _ = "STUB: not implemented"; return }

func (c *context) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

// cooked mode, we stash the header

// this cancels any pending send or receive calls

// for best effort case, we just immediately go the
// reqMsg, and schedule sending.  No waiting.
// This means that if the message cannot be delivered
// immediately, it will still get a chance later.

// also does a wake-up

// This sleeps until we are picked for scheduling.
// It is responsible for providing the blocking semantic and
// ultimately back-pressure.  Note that we will "continue" if
// sending is canceled by a subsequent send.

func (c *context) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *context) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *context) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *context) Close() error { _ = "STUB: not implemented"; return nil }

func (s *socket) GetOption(option string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) SetOption(option string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

// We are closing this pipe, so we need to
// immediately reschedule it.

// If there is no resend time, then we need to simply
// discard the message, because it's not necessarily idempotent.

func (*socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

// NewProtocol allocates a new protocol implementation.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// quasi-random

// NewSocket allocates a new Socket using the REQ protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
