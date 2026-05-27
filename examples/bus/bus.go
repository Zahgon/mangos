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

// bus implements a bus example.
//
// To use:
//
//	$ go build .
//	$ url0=tcp://127.0.0.1:40890
//	$ url1=tcp://127.0.0.1:40891
//	$ url2=tcp://127.0.0.1:40892
//	$ url3=tcp://127.0.0.1:40893
//	$ ./bus node0 $url0 $url1 $url2 & node0=$!
//	$ ./bus node1 $url1 $url2 $url3 & node1=$!
//	$ ./bus node2 $url2 $url3 & node2=$!
//	$ ./bus node3 $url3 $url0 & node3=$!
//	$ sleep 5
//	$ kill $node0 $node1 $node2 $node3
package main

import (
	"fmt"
	"os"

	// register transports
	_ "go.nanomsg.org/mangos/v3/transport/all"
)

func die(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

func node(args []string) { _ = "STUB: not implemented"; return }

// wait for everyone to start listening

// wait for everyone to join

func main() {
	if len(os.Args) > 3 {
		node(os.Args)
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "Usage: bus <NODENAME> <URL> <URL>... \n")
	os.Exit(1)
}
