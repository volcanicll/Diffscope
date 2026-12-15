// Command diffscope opens Diffscope on a repository's changes: the
// uncommitted ones, a commit, a branch's, or a pull request's.
//
// The app itself lives in internal/app; this is only the entry point the
// go tool builds.
package main

import (
	"os"

	"github.com/volcanicll/diffscope/internal/app"
)

func main() {
	app.Run(os.Args[1:])
}
