// Command snipple is the Snipple server binary. A-02 and A-07 add its modes.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "usage: snipple <api|worker|fetcher|migrate|openapi>")
	os.Exit(2)
}
