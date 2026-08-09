package main

import "mimir/cmd/daemon/pkg/internals/daemon"

func main() {
	s, err := daemon.NewServer()
	if err != nil {
		panic(err)
	}

	s.Run()
}
