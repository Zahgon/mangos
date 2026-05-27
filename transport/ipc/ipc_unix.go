//go:build !windows && !plan9 && !js
// +build !windows,!plan9,!js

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

// Package ipc implements the IPC transport on top of UNIX domain sockets.
// To enable it simply import it.
package ipc

import (
	"net"
	"sync"
	"syscall"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

const (
	// Transport implements IPC.
	Transport = ipcTran(0)
)

func init() {
	transport.RegisterTransport(Transport)
}

type dialer struct {
	addr       *net.UnixAddr
	proto      transport.ProtocolInfo
	hs         transport.Handshaker
	maxRcvSize int
	lock       sync.Mutex
}

// Dial implements the Dialer Dial method
func (d *dialer) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

// SetOption implements Dialer SetOption method.
func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// GetOption implements Dialer GetOption method.
func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type listener struct {
	addr       *net.UnixAddr
	proto      transport.ProtocolInfo
	listener   *net.UnixListener
	hs         transport.Handshaker
	closeQ     chan struct{}
	closed     bool
	maxRcvSize int
	owner      int
	group      int
	chown      bool
	mode       uint32
	chmod      bool
	once       sync.Once
	lock       sync.Mutex
}

// Listen implements the PipeListener Listen method.
func (l *listener) Listen() error { _ = "STUB: not implemented"; return nil }

// Best effort to update permissions -- note that this can fail for various reasons,
// and it is unadvisable to rely too strongly upon it.  (It isn't portable at least.)

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

// Accept implements the PipeListener Accept method.
func (l *listener) Accept() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

// Close implements the PipeListener Close method.
func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

// SetOption implements a stub PipeListener SetOption method.
func (l *listener) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// GetOption implements a stub PipeListener GetOption method.
func (l *listener) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (l *listener) removeStaleIPC() { _ = "STUB: not implemented"; return }

// if it's not a socket, then leave it alone!

type ipcTran int

// Scheme implements the Transport Scheme method.
func (ipcTran) Scheme() string {
	_ = "STUB: not implemented"

	// NewDialer implements the Transport NewDialer method.
	return ""
}

func (t ipcTran) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

// ignoring the errors, because this cannot fail on POSIX systems;
// the only error conditions are if the network is not "unix"

// NewListener implements the Transport NewListener method.
func (t ipcTran) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}

// ignoring the errors, as it cannot fail.

func isSyscallError(err error, code syscall.Errno) bool { _ = "STUB: not implemented"; return false }
