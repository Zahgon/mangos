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

// SetTTLZero tests that a given socket fails to set a TTL of zero.
func SetTTLZero(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// expected result

// SetTTLNegative tests that a given socket fails to set a negative TTL.
func SetTTLNegative(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// expected result

// SetTTLTooBig tests that a given socket fails to set a very large TTL.
func SetTTLTooBig(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// expected result

// SetTTLNotInt tests that a given socket fails to set a non-integer TTL.
func SetTTLNotInt(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// expected result

// SetTTL tests that we can set a valid TTL, and get the same value back.
func SetTTL(t *testing.T, f func() (mangos.Socket, error)) { _ = "STUB: not implemented"; return }

// TTLDropTest is a generic test for dropping based on TTL expiration.
// F1 makes the Client socket, f2 makes the Server socket.
func TTLDropTest(t *testing.T,
	cli func() (mangos.Socket, error),
	srv func() (mangos.Socket, error),
	rawcli func() (mangos.Socket, error),
	rawsrv func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// Now make the device chain

// Wait for the various connections to plumb up

// At this point, we can issue requests on clis[0], and read them from
// srvs[nhop-1].

// Now try setting the option.
