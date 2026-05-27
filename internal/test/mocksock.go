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

package test

import (
	"sync"
	"time"

	"go.nanomsg.org/mangos/v3/protocol"
)

// This file implements a mock socket, useful for testing.

// mockSock is a dumb pass through mock of a socket.
type mockSock struct {
	recvQ      chan *protocol.Message
	sendQ      chan *protocol.Message
	closeQ     chan struct{}
	proto      uint16
	peer       uint16
	name       string
	peerName   string
	sendExpire time.Duration
	recvExpire time.Duration
	once       sync.Once
	lock       sync.Mutex
	raw        interface{}
	rawError   error
}

func (s *mockSock) Close() error { _ = "STUB: not implemented"; return nil }

func (s *mockSock) SendMsg(m *protocol.Message) error { _ = "STUB: not implemented"; return nil }

func (s *mockSock) RecvMsg() (*protocol.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *mockSock) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *mockSock) SetOption(name string, val interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *mockSock) Info() protocol.Info { _ = "STUB: not implemented"; return *new(protocol.Info) }

type mockSockPipe struct {
	p      protocol.Pipe
	closeQ chan struct{}
	once   sync.Once
}

func (p *mockSockPipe) close() { _ = "STUB: not implemented"; return }

func (s *mockSock) sender(p *mockSockPipe) { _ = "STUB: not implemented"; return }

func (s *mockSock) receiver(p *mockSockPipe) { _ = "STUB: not implemented"; return }

func (s *mockSock) AddPipe(pp protocol.Pipe) error { _ = "STUB: not implemented"; return nil }

func (*mockSock) RemovePipe(pp protocol.Pipe) { _ = "STUB: not implemented"; return }

func (*mockSock) OpenContext() (protocol.Context, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Context), nil
}

// GetMockSocket returns a mock socket.
func GetMockSocket() protocol.Socket { _ = "STUB: not implemented"; return *new(protocol.Socket) }

// GetMockSocketRaw is an extended form to get a mocked socket, with particular
// properties set (including the response to GetOption() for Raw.)
func GetMockSocketRaw(proto, peer uint16, name, peerName string, raw interface{}, err error) protocol.Socket {
	_ = "STUB: not implemented"
	return *new(protocol.Socket)
}

// NewMockSocket returns a mock socket, and nil.
func NewMockSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}

// GetMockSocketEx returns a socket for a specific protocol.
func GetMockSocketEx(proto uint16, name string) protocol.Socket {
	_ = "STUB: not implemented"
	return *new(protocol.Socket)
}
