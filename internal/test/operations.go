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
	"testing"

	"go.nanomsg.org/mangos/v3"
)

// CannotSend verifies that the socket cannot send.
func CannotSend(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// Not all protocols support this option, but try.

// CannotRecv verifies that the socket cannot recv.
func CannotRecv(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// GetSocket returns a socket using the constructor function.
func GetSocket(t *testing.T, f func() (mangos.Socket, error)) mangos.Socket {
	_ = "STUB: not implemented"
	return *new(mangos.Socket)
}

// MustClose closes the socket.
func MustClose(t *testing.T, s mangos.Socket) { _ = "STUB: not implemented"; return }

// MustGetInfo returns the Info for the socket.
func MustGetInfo(t *testing.T, f func() (mangos.Socket, error)) mangos.ProtocolInfo {
	_ = "STUB: not implemented"
	return *new(mangos.ProtocolInfo)
}

// ConnectPairVia connects two sockets using the given address.  The pipe event
// hook is used for this operation, and the function does not return until both
// sockets have seen the connection.
func ConnectPairVia(t *testing.T, addr string, s1, s2 mangos.Socket, o1, o2 map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// ConnectPair is like ConnectPairVia but uses inproc.
func ConnectPair(t *testing.T, s1 mangos.Socket, s2 mangos.Socket) {
	_ = "STUB: not implemented"
	return
}

func MustRecv(t *testing.T, s mangos.Socket) []byte { _ = "STUB: not implemented"; return nil }

func MustNotRecv(t *testing.T, s mangos.Socket, err error) { _ = "STUB: not implemented"; return }

func MustRecvMsg(t *testing.T, s mangos.Socket) *mangos.Message {
	_ = "STUB: not implemented"
	return nil
}

func MustSendMsg(t *testing.T, s mangos.Socket, m *mangos.Message) {
	_ = "STUB: not implemented"
	return
}

func MustSend(t *testing.T, s mangos.Socket, b []byte) { _ = "STUB: not implemented"; return }

func MustSendString(t *testing.T, s mangos.Socket, m string) { _ = "STUB: not implemented"; return }

func MustRecvString(t *testing.T, s mangos.Socket, m string) { _ = "STUB: not implemented"; return }
