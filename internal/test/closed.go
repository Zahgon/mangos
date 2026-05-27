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

// VerifyClosedSend verifies that Send on the socket created returns protocol.ErrClosed if it is closed.
func VerifyClosedSend(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyClosedRecv verifies that Recv on the socket created returns protocol.ErrClosed if it is closed.
func VerifyClosedRecv(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyClosedClose verifies that Close on an already closed socket returns protocol.ErrClosed.
func VerifyClosedClose(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyClosedListen verifies that Listen returns protocol.ErrClosed on a closed socket.
func VerifyClosedListen(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyClosedDial verifies that Dial returns protocol.ErrClosed on a closed socket.
func VerifyClosedDial(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

func VerifyClosedAddPipe(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// The pipe is connected, but then immediately detached.

func VerifyClosedContext(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}
