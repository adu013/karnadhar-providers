package main

import (
	"fmt"
	"os"

	"github.com/adu013/karnadhar/pkg/sdk"
)

func main() {
	if err := sdk.Serve(Setup); err != nil {
		fmt.Fprintf(os.Stderr, "karnadhar-provider-aws: %v\n", err)
		os.Exit(1)
	}
}
