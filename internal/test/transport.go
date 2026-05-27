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
	"net"
	"testing"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

type tranOption interface {
	SetOption(string, interface{}) error
	GetOption(string) (interface{}, error)
}

func getTranPair(t *testing.T, tran transport.Transport) (mangos.Dialer, mangos.Listener, mangos.Socket, mangos.Socket) {
	_ = "STUB: not implemented"
	return *new(mangos.Dialer), *new(mangos.Listener), *new(mangos.Socket), *new(mangos.Socket)
}

func getScratchAddr(tran transport.Transport) string { _ = "STUB: not implemented"; return "" }

// TranVerifyBoolOption verifies that a bool option behaves properly.
func TranVerifyBoolOption(t *testing.T, tran transport.Transport, name string) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyIntOption verifies that an int option behaves properly.
func TranVerifyIntOption(t *testing.T, tran transport.Transport, name string) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyDurationOption verifies that a time.Duration option behaves properly.
func TranVerifyDurationOption(t *testing.T, tran transport.Transport, name string) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyNoDelayOption verifies that NoDelay is always true.
func TranVerifyNoDelayOption(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// But it must not work

// TranVerifyKeepAliveOption verifies that keep alive options work.
func TranVerifyKeepAliveOption(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// First verify that the base types work

// Now try setting various things.

// Setting the legacy option to true

// Setting the legacy option to false

// Setting the duration to zero (on)

// TranVerifyTLSConfigOption verifies that OptionTLSConfig works properly.
func TranVerifyTLSConfigOption(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyInvalidOption verifies that an invalid option behaves properly.
func TranVerifyInvalidOption(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// Dialer first.

// TranVerifyScheme verifies that we get the right scheme.  It also tries
// an invalid scheme.
func TranVerifyScheme(t *testing.T, tran transport.Transport) { _ = "STUB: not implemented"; return }

// TranVerifyConnectionRefused verifies that connection is refused if no listener.
func TranVerifyConnectionRefused(t *testing.T, tran transport.Transport, opts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// Windows won't let us validate properly

// TranVerifyDuplicateListen verifies that we can't bind to the same address twice.
func TranVerifyDuplicateListen(t *testing.T, tran transport.Transport, opts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// Cannot validate ErrAddrInUse because Windows

// TranVerifyListenAndAccept verifies that we can establish the connection.
func TranVerifyListenAndAccept(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyAcceptWithoutListen verifies that we can't call accept if we
// did not first call listen.
func TranVerifyAcceptWithoutListen(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyMaxRecvSize verifies the transport handles maximum receive size properly.
func TranVerifyMaxRecvSize(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// Now try setting the option

// At this point, we can issue requests on rq, and read them from rp.

// TranVerifyHandshakeFail verifies that we fail if the protocols mismatch.
func TranVerifyHandshakeFail(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifySendRecv just verifies basic send and receive.
func TranVerifySendRecv(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyAnonymousPort is used by TCP based transports to verify that using
// a wild card port address works. The addr is an address using a wild card
// port (usually port 0).
func TranVerifyAnonymousPort(t *testing.T, addr string, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// First get the listener.

// Impossible to dial to a wildcard address

// TranVerifyPipeOptions verifies that the LocalAddr, RemoteAddr and invalid
// options all behave as we expect.
func TranVerifyPipeOptions(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyBadLocalAddress is used to verify that a given address cannot be
// listened to.  This could be for an address that we cannot resolve a name
// for, or an address that we do not have an IP address for.  The failure can
// occur at either listener allocation time, or when trying to bind.
func TranVerifyBadLocalAddress(t *testing.T, addr string, opts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyBadRemoteAddress is used to verify that a given address cannot be
// dialed to.  This could be for an address that we cannot resolve a name
// for, or an address is known to be otherwise impossible or invalid.
func TranVerifyBadRemoteAddress(t *testing.T, addr string, opts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyBadAddress is used to verify that certain addresses are invalid
// and cannot be used for dialing or listening.  This is useful, for example,
// when checking that DNS failures are handled properly.
func TranVerifyBadAddress(t *testing.T, addr string, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyListenerClosed verifies that the listener behaves after closed.
func TranVerifyListenerClosed(t *testing.T, tran transport.Transport, opts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// this might succeed or fail, we don't care.

// Now async

// TranVerifyDialNoCert verifies that we fail to dial if we lack a Server cert.
func TranVerifyDialNoCert(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// Unfortunately the tls package doesn't allow us to distinguish
// the various errors.

// TranVerifyDialInsecure verifies InsecureSkipVerify.
func TranVerifyDialInsecure(t *testing.T, tran transport.Transport) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyMessageSizes verifies we can transport a variety of message sizes
func TranVerifyMessageSizes(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// And back down:

// TranVerifyMessageHeader verifies that message headers are transmitted.
func TranVerifyMessageHeader(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// TranVerifyPipeAddresses performs basic validation of pipe address options.
func TranVerifyPipeAddresses(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// Now Send it back the other way.

// TranVerifyPipeOptions2 verifies standard pipe Options.
func TranVerifyPipeOptions2(t *testing.T, tran transport.Transport, dOpts, lOpts map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// type connHeader struct {
// 	Zero     byte // must be zero
// 	S        byte // 'S'
// 	P        byte // 'P'
// 	Version  byte // only zero at present
// 	Proto    uint16
// 	Reserved uint16 // always zero at present
// }

// TranSendConnBadHandshakes just sends garbage handshakes.
func TranSendConnBadHandshakes(t *testing.T, dial func() (net.Conn, error)) {
	_ = "STUB: not implemented"
	return
}

// TranConnHandshake just performs the handshake, the conn should be connected.
func TranConnHandshake(t *testing.T, c net.Conn, proto uint16) { _ = "STUB: not implemented"; return }

// Zero
// S
// P
// Version
// Proto Hi byte
// Proto Lo byte
// Reserved Hi
// Reserved Lo

// TranSendBadMessages opens new connections and sends garbage to them.
func TranSendBadMessages(t *testing.T, proto uint16, isipc bool, dial func() (net.Conn, error)) {
	_ = "STUB: not implemented"
	return
}
