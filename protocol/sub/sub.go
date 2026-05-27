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

// Package sub implements the SUB protocol.  This protocol receives messages
// from publishers (PUB peers).  The messages are filtered based on
// subscription, such that only subscribed messages (see OptionSubscribe) are
// received.
//
// Note that in order to receive any messages, at least one subscription must
// be present.  If no subscription is present (the default state), receive
// operations will block forever.
package sub

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// Protocol identity information.
const (
	Self     = protocol.ProtoSub
	Peer     = protocol.ProtoPub
	SelfName = "sub"
	PeerName = "pub"
)

type socket struct {
	master *context
	ctxs   map[*context]struct{}
	closed bool
	sync.Mutex
}

type pipe struct {
	s *socket
	p protocol.Pipe
}

type context struct {
	recvQLen   int
	recvQ      chan *protocol.Message
	closeQ     chan struct{}
	sizeQ      chan struct{}
	recvExpire time.Duration
	closed     bool
	subs       [][]byte
	s          *socket
}

const defaultQLen = 128

func (*context) SendMsg(*protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (c *context) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (c *context) Close() error { _ = "STUB: not implemented"; return nil }

func (*socket) SendMsg(*protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (p *pipe) receiver() { _ = "STUB: not implemented"; return }

// Matched, send it up.  Best effort.
// As we are passing this to the user,
// we need to ensure that the message
// may be modified.

// We have made room, and as we are
// holding the lock, we are guaranteed
// to be able to enqueue another
// message. (No other pipe can
// get in right now.)
// NB: If we ever do work to break
// up the locking, we will need to
// revisit this.

func (s *socket) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RemovePipe(protocol.Pipe) { _ = "STUB: not implemented"; return }

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

func (p *pipe) close() { _ = "STUB: not implemented"; return }

func (c *context) matches(m *protocol.Message) bool { _ = "STUB: not implemented"; return false }

func (c *context) subscribe(topic []byte) error { _ = "STUB: not implemented"; return nil }

// Already present

// We need a full data copy of our own.

func (c *context) unsubscribe(topic []byte) error { _ = "STUB: not implemented"; return nil }

// Because we have changed the subscription,
// we may have messages in the channel that
// we don't want any more.  Lets prune those.

// We're holding the lock, so nothing else
// can contend for this (pipes must be
// waiting) -- so this is guaranteed not to
// block.

// Subscription not present

func (c *context) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *context) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

func (s *socket) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) SetOption(name string, val interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

// NewProtocol returns a new protocol implementation.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// NewSocket allocates a new Socket using the SUB protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
