// Copyright 2018 The Mangos Authors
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

// pair implements a pair example.  node0 is a listening
// pair socket, and node1 is a dialing pair socket.
//
// To use:
//
//	$ go build .
//	$ url=tcp://127.0.0.1:40899
//	$ ./pair node0 $url & node0=$!
//	$ ./pair node1 $url & node1=$!
//	$ sleep 3
//	$ kill $node0 $node1
package main

import (
	"fmt"
	"os"

	"go.nanomsg.org/mangos/v3"

	// register transports
	_ "go.nanomsg.org/mangos/v3/transport/all"
)

func die(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

func sendName(sock mangos.Socket, name string) { _ = "STUB: not implemented"; return }

func recvName(sock mangos.Socket, name string) { _ = "STUB: not implemented"; return }

func sendRecv(sock mangos.Socket, name string) { _ = "STUB: not implemented"; return }

func node0(url string) { _ = "STUB: not implemented"; return }

func node1(url string) { _ = "STUB: not implemented"; return }

func main() {
	if len(os.Args) > 2 && os.Args[1] == "node0" {
		node0(os.Args[2])
		os.Exit(0)
	}
	if len(os.Args) > 2 && os.Args[1] == "node1" {
		node1(os.Args[2])
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "Usage: pair node0|node1 <URL>\n")
	os.Exit(1)
}
