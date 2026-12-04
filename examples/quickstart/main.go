// Command quickstart demonstrates context-aware policy loading with the public
// analysis and policy packages. It validates shared policy structure and prints
// an inventory count, not analyzer-specific configuration or target findings.
// The caller owns output; this command does not load or execute target packages.
//
// Deprecated: go-analysis is replaced by Glippy and will be archived; it
// receives no further fixes, including security fixes. Use the policy rules
// in Glippy v1.1.0 and later instead; see https://github.com/faustbrian/glippy.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	shared "github.com/faustbrian/go-analysis/analysis"
	"github.com/faustbrian/go-analysis/policy"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string, output io.Writer) error {
	if len(arguments) != 1 {
		return fmt.Errorf("usage: quickstart <analysis.yml>")
	}
	registry, err := policy.Builtin()
	if err != nil {
		return fmt.Errorf("build rule registry: %w", err)
	}
	config, err := shared.LoadConfigContext(ctx, arguments[0], registry.IDs())
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(
		output,
		"loaded policy version %d with %d governed rules\n",
		config.Version,
		len(registry.IDs()),
	)
	return err
}
