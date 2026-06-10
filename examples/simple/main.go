// Simple example: shows a spinner for 3 seconds, then reports success.
package main

import (
	"time"

	sp "github.com/allisonhere/cli-spinners"
)

func main() {
	s := sp.New(sp.All["helix"])
	s.Prefix("Working ")
	s.Start()

	time.Sleep(3 * time.Second)
	s.Success("All done!")
}
