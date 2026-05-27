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

// pipeline implements a one way pipe example.  node0 is a listening
// pull socket, and node1 is a dialing push socket.
//
// To use:
//
//	$ go build .
//	$ url=tcp://127.0.0.1:40899
//	$ ./pipeline node0 $url & node0=$! && sleep 1
//	$ ./pipeline node1 $url "Hello, World."
//	$ ./pipeline node1 $url "Goodbye."
//	$ kill $node0
package main

import (
	"fmt"
	"os"

	// register transports
	_ "go.nanomsg.org/mangos/v3/transport/all"
)

func die(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

func node0(url string) { _ = "STUB: not implemented"; return }

// Could also use sock.RecvMsg to get header

func node1(url string, msg string) { _ = "STUB: not implemented"; return }

func main() {
	if len(os.Args) > 2 && os.Args[1] == "node0" {
		node0(os.Args[2])
		os.Exit(0)
	}
	if len(os.Args) > 3 && os.Args[1] == "node1" {
		node1(os.Args[2], os.Args[3])
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr,
		"Usage: pipeline node0|node1 <URL> <ARG> ...\n")
	os.Exit(1)
}
