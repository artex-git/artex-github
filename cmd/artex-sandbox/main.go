package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/artex-ops/artex-sandbox/internal/policy"
)

func main() {
	target := flag.String("target", "lab.internal.local", "target host for authorized assessment")
	allow := flag.String("allow", "lab.internal.local", "comma-separated authorized scope allowlist")
	flag.Parse()

	list := strings.Split(*allow, ",")
	ok := policy.IsAllowed(*target, list)
	fmt.Printf("artex-github | target=%s | in_scope=%v | approval_gate=required\n", *target, ok)
	if !ok {
		os.Exit(1)
	}
}
