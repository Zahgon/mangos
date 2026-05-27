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
	"testing"
	"time"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/protocol"
	"go.nanomsg.org/mangos/v3/transport"
)

// This file implements a mock transport, useful for testing.

// ListenerDialer does both Listen and Dial.  (That is, it is both
// a dialer and a listener at once.)
type mockCreator struct {
	pipeQ       chan MockPipe
	closeQ      chan struct{}
	errorQ      chan error
	proto       uint16
	deferClose  bool // sometimes we don't want close to really work yet
	closed      bool
	addr        string
	maxRecvSize int
	lock        sync.Mutex
}

// mockPipe implements a mocked transport.Pipe
type mockPipe struct {
	lProto     uint16
	rProto     uint16
	closeQ     chan struct{}
	recvQ      chan *mangos.Message
	sendQ      chan *mangos.Message
	recvErrQ   chan error
	sendErrQ   chan error
	deferClose bool
	closed     bool
	lock       sync.Mutex
	initOnce   sync.Once
}

func (mp *mockPipe) init() {
	mp.initOnce.Do(func() {
		mp.recvQ = make(chan *mangos.Message)
		mp.sendQ = make(chan *mangos.Message)
		mp.closeQ = make(chan struct{})
		mp.recvErrQ = make(chan error, 1)
		mp.sendErrQ = make(chan error, 1)
	})
}

func (mp *mockPipe) SendQ() <-chan *protocol.Message { _ = "STUB: not implemented"; return nil }

func (mp *mockPipe) RecvQ() chan<- *protocol.Message { _ = "STUB: not implemented"; return nil }

func (mp *mockPipe) InjectSendError(e error) { _ = "STUB: not implemented"; return }

func (mp *mockPipe) InjectRecvError(e error) { _ = "STUB: not implemented"; return }

func (mp *mockPipe) Send(m *mangos.Message) error { _ = "STUB: not implemented"; return nil }

func (mp *mockPipe) Recv() (*mangos.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (mp *mockPipe) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (mp *mockPipe) Close() error { _ = "STUB: not implemented"; return nil }

func (mp *mockPipe) DeferClose(later bool) { _ = "STUB: not implemented"; return }

func (mp *mockPipe) MockRecvMsg(d time.Duration) (*protocol.Message, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (mp *mockPipe) MockSendMsg(m *protocol.Message, d time.Duration) error {
	_ = "STUB: not implemented"
	return nil
}

// NewMockPipe creates a mocked transport pipe.
func NewMockPipe(lProto, rProto uint16) MockPipe { _ = "STUB: not implemented"; return *new(MockPipe) }

// MockPipe is a mocked transport pipe.
type MockPipe interface {
	// SendQ obtains the send queue.  Test code can read from this
	// to get messages sent by the socket.
	SendQ() <-chan *protocol.Message

	// RecvQ obtains the recv queue.  Test code can write to this
	// to send message to the socket.
	RecvQ() chan<- *protocol.Message

	// InjectSendError is used to inject an error that will be seen
	// by the next Send() operation.
	InjectSendError(error)

	// InjectRecvError is used to inject an error that will be seen
	// by the next Recv() operation.
	InjectRecvError(error)

	// DeferClose defers closing.
	DeferClose(deferring bool)

	// MockSendMsg lets us inject a message into the queue.
	MockSendMsg(*protocol.Message, time.Duration) error

	// MockRecvMsg lets us attempt to receive a message.
	MockRecvMsg(time.Duration) (*protocol.Message, error)

	transport.Pipe
}

// MockCreator is an abstraction of both dialers and listeners, which
// allows us to test various transport failure conditions.
type MockCreator interface {
	// NewPipe creates a Pipe, but does not add it.  The pipe will
	// use the assigned peer protocol.
	NewPipe(peer uint16) MockPipe

	// AddPipe adds the given pipe, returning an error if there is
	// no room to do so in the pipeQ.
	AddPipe(pipe MockPipe) error

	// DeferClose is used to defer close operations.  If Close()
	// is called, and deferring is false, then the close
	// will happen immediately.
	DeferClose(deferring bool)

	// Close is used to close the creator.
	Close() error

	// These are methods from transport, for Dialer and Listener.

	// Dial simulates dialing
	Dial() (transport.Pipe, error)

	// Listen simulates listening
	Listen() error

	// Accept simulates accepting.
	Accept() (transport.Pipe, error)

	// GetOption simulates getting an option.
	GetOption(string) (interface{}, error)

	// SetOption simulates setting an option.
	SetOption(string, interface{}) error

	// Address returns the address.
	Address() string

	// InjectError is used to inject a single error.
	InjectError(error)
}

func (mc *mockCreator) InjectError(e error) { _ = "STUB: not implemented"; return }

func (mc *mockCreator) getPipe() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (mc *mockCreator) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (mc *mockCreator) Accept() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (mc *mockCreator) Listen() error { _ = "STUB: not implemented"; return nil }

func (mc *mockCreator) SetOption(name string, val interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// These are magical values used for test validation.

func (mc *mockCreator) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewPipe just returns a ready pipe with the local peer set up.
func (mc *mockCreator) NewPipe(peer uint16) MockPipe {
	_ = "STUB: not implemented"
	return *new(MockPipe)
}

// AddPipe adds a pipe.
func (mc *mockCreator) AddPipe(mp MockPipe) error { _ = "STUB: not implemented"; return nil }

// DeferClose is used to hold off the close to simulate a the endpoint
// still creating pipes even after close.  It doesn't actually do a close,
// but if this is disabled, and Close() was called previously, then the
// close will happen immediately.
func (mc *mockCreator) DeferClose(b bool) { _ = "STUB: not implemented"; return }

// Close closes the endpoint, but only if SkipClose is false.
func (mc *mockCreator) Close() error { _ = "STUB: not implemented"; return nil }

func (mc *mockCreator) Address() string { _ = "STUB: not implemented"; return "" }

type mockTransport struct{}

func (mockTransport) Scheme() string { _ = "STUB: not implemented"; return "" }

func (mt mockTransport) newCreator(addr string, sock mangos.Socket) (MockCreator, error) {
	_ = "STUB: not implemented"
	return *new(MockCreator), nil
}

func (mt mockTransport) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}

func (mt mockTransport) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

// AddMockTransport registers the mock transport.
func AddMockTransport() { _ = "STUB: not implemented"; return }

// GetMockListener returns a listener that creates mock pipes.
func GetMockListener(t *testing.T, s mangos.Socket) (mangos.Listener, MockCreator) {
	_ = "STUB: not implemented"
	return *new(mangos.Listener), *new(MockCreator)
}

// GetMockDialer returns a dialer that creates mock pipes.
func GetMockDialer(t *testing.T, s mangos.Socket) (mangos.Dialer, MockCreator) {
	_ = "STUB: not implemented"
	return *new(mangos.Dialer), *new(MockCreator)
}

// MockAddPipe simulates adding a pipe.
func MockAddPipe(t *testing.T, s mangos.Socket, c MockCreator, p MockPipe) mangos.Pipe {
	_ = "STUB: not implemented"
	return *new(mangos.Pipe)
}

// MockConnect simulates connecting a pipe.
func MockConnect(t *testing.T, s mangos.Socket) (MockPipe, mangos.Pipe) {
	_ = "STUB: not implemented"
	return *new(MockPipe), *new(mangos.Pipe)
}

// MockMustSendMsg ensures that the pipe sends a message.
func MockMustSendMsg(t *testing.T, p MockPipe, m *mangos.Message, d time.Duration) {
	_ = "STUB: not implemented"
	return
}

// MockMustSend ensures that the pipe sends a message with the body given.
func MockMustSend(t *testing.T, p MockPipe, data []byte, d time.Duration) {
	_ = "STUB: not implemented"
	return
}

// MockMustSendStr ensures that the pipe sends a message with a payload
// containing the given string.
func MockMustSendStr(t *testing.T, p MockPipe, str string, d time.Duration) {
	_ = "STUB: not implemented"
	return
}

// MockMustRecvStr ensures that the pipe receives a message with the payload
// equal to the string.
func MockMustRecvStr(t *testing.T, p MockPipe, str string, d time.Duration) {
	_ = "STUB: not implemented"
	return
}

// AddrMock returns a generic address for mock sockets.
func AddrMock() string { _ = "STUB: not implemented"; return "" }
