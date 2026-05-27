//go:build windows
// +build windows

// Copyright 2020 The Mangos Authors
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

// Package ipc implements the IPC transport on top of Windows Named Pipes.
// To enable it simply import it.
package ipc

import (
	"net"
	"sync"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

const Transport = ipcTran(0)

func init() {
	transport.RegisterTransport(Transport)
}

type dialer struct {
	path        string
	proto       transport.ProtocolInfo
	hs          transport.Handshaker
	recvMaxSize int
	lock        sync.Mutex
}

// Dial implements the PipeDialer Dial method.
func (d *dialer) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

// SetOption implements a stub PipeDialer SetOption method.
func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// GetOption implements a stub PipeDialer GetOption method.
func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type listener struct {
	path             string
	proto            transport.ProtocolInfo
	listener         net.Listener
	hs               transport.Handshaker
	closed           bool
	recvMaxSize      int
	outputBufferSize int32
	inputBufferSize  int32
	securityDesc     string
	once             sync.Once
	lock             sync.Mutex
}

// Listen implements the PipeListener Listen method.
func (l *listener) Listen() error { _ = "STUB: not implemented"; return nil }

// Generally this will be ErrClosed

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

// Accept implements the the PipeListener Accept method.
func (l *listener) Accept() (mangos.TranPipe, error) {
	_ = "STUB: not implemented"
	return *new(mangos.TranPipe), nil
}

// Close implements the PipeListener Close method.
func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

// SetOption implements a stub PipeListener SetOption method.
func (l *listener) SetOption(name string, val interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// GetOption implements a stub PipeListener GetOption method.
func (l *listener) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type ipcTran int

// Scheme implements the Transport Scheme method.
func (ipcTran) Scheme() string {
	_ = "STUB: not implemented"

	// NewDialer implements the Transport NewDialer method.
	return ""
}

func (t ipcTran) NewDialer(address string, sock mangos.Socket) (mangos.TranDialer, error) {
	_ = "STUB: not implemented"
	return *new(mangos.TranDialer), nil
}

// NewListener implements the Transport NewListener method.
func (t ipcTran) NewListener(address string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}
