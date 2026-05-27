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

// VerifyInvalidOption verifies that invalid options fail.
func VerifyInvalidOption(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyOptionDuration validates time.Duration options
func VerifyOptionDuration(t *testing.T, f func() (mangos.Socket, error), option string) {
	_ = "STUB: not implemented"
	return
}

// VerifyOptionInt validates integer options.
func VerifyOptionInt(t *testing.T, f func() (mangos.Socket, error), option string) {
	_ = "STUB: not implemented"
	return
}

// VerifyOptionQLen validates queue length options.
func VerifyOptionQLen(t *testing.T, f func() (mangos.Socket, error), option string) {
	_ = "STUB: not implemented"
	return
}

// Queue lengths are not permitted to be negative.

// VerifyOptionBool validates bool options.
func VerifyOptionBool(t *testing.T, f func() (mangos.Socket, error), option string) {
	_ = "STUB: not implemented"
	return
}

// VerifyOptionTTL validates OptionTTL.
func VerifyOptionTTL(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// VerifyOptionMaxRecvSize validates OptionMaxRecvSize.
func VerifyOptionMaxRecvSize(t *testing.T, f func() (mangos.Socket, error)) {
	_ = "STUB: not implemented"
	return
}

// Max Receive size must not be negative.

// Can set it to zero.

// Can set it to some other values
