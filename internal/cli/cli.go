// Package cli parses the veyra command line. It uses the stdlib flag package
// plus a small arg-reordering shim so documented flags-after-path forms such as
// `veyra . --seed 12345` parse correctly (stdlib flag.Parse stops at the first
// positional argument).
package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/cryskram/veyra/internal/config"
)

// Options is the result of parsing the command line.
type Options struct {
	Overrides config.Overrides
	Path      string
	Output    string
	ShowHelp  bool
}

// Parse parses args (excluding the program name).
func Parse(args []string) (Options, error) {
	var o Options

	fs := flag.NewFlagSet("veyra", flag.ContinueOnError)
	fs.SetOutput(discard{})
	fs.Usage = func() {}

	var (
		source = fs.String("source", "", "source to visualize (git, filesystem, deps, auto)")
		style  = fs.String("style", "", "visual style (constellation, circuit, minimal)")
		layout = fs.String("layout", "", "layout (force, radial, hierarchical)")
		theme  = fs.String("theme", "", "theme id")
		size   = fs.String("size", "", "canvas size as WIDTHxHEIGHT (e.g. 3840x2160)")
		seed   = fs.Int64("seed", 0, "explicit deterministic seed")
		output = fs.String("output", "", "output path")
		help   = fs.Bool("help", false, "show help")
	)
	fs.BoolVar(help, "h", false, "show help")

	reordered := reorderFlags(args, fs)
	if err := fs.Parse(reordered); err != nil {
		return o, err
	}

	o.ShowHelp = *help
	o.Output = *output
	if rest := fs.Args(); len(rest) > 0 {
		o.Path = rest[0]
	}

	set := func(dst **string, v string) {
		if v != "" {
			*dst = ptr(v)
		}
	}
	set(&o.Overrides.Source, *source)
	set(&o.Overrides.Style, *style)
	set(&o.Overrides.Layout, *layout)
	set(&o.Overrides.Theme, *theme)
	if *size != "" {
		w, h, err := parseSize(*size)
		if err != nil {
			return o, err
		}
		o.Overrides.Width = &w
		o.Overrides.Height = &h
	}
	if *seed != 0 {
		o.Overrides.Seed = ptr(*seed)
	}

	return o, nil
}

// reorderFlags moves all flag tokens (and their value tokens) ahead of the
// first positional argument so the flag set can parse flags that appeared
// after the path. It classifies tokens against the flag set so bool flags are
// not treated as consuming the next argument.
func reorderFlags(args []string, fs *flag.FlagSet) []string {
	var flags, positionals []string
	i := 0
	for i < len(args) {
		a := args[i]
		if len(a) < 2 || a[0] != '-' || a == "--" {
			positionals = append(positionals, a)
			i++
			continue
		}

		name := strings.TrimLeft(a, "-")
		hasEq := strings.Contains(name, "=")
		bare := strings.SplitN(name, "=", 2)[0]

		flags = append(flags, a)
		if !hasEq {
			if f := fs.Lookup(bare); f != nil {
				// Consume the following value token for non-bool flags.
				if bv, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !bv.IsBoolFlag() {
					if i+1 < len(args) {
						flags = append(flags, args[i+1])
						i++
					}
				}
			}
			// Unknown flags are left as-is; flag.Parse reports them.
		}
		i++
	}
	return append(flags, positionals...)
}

// parseSize parses "WIDTHxHEIGHT".
func parseSize(s string) (int, int, error) {
	idx := strings.IndexByte(s, 'x')
	if idx < 0 {
		idx = strings.IndexByte(s, 'X')
	}
	if idx < 0 {
		return 0, 0, fmt.Errorf("cli: invalid --size %q (want WIDTHxHEIGHT)", s)
	}
	w, err := strconv.Atoi(s[:idx])
	if err != nil {
		return 0, 0, fmt.Errorf("cli: invalid --size width %q", s[:idx])
	}
	h, err := strconv.Atoi(s[idx+1:])
	if err != nil {
		return 0, 0, fmt.Errorf("cli: invalid --size height %q", s[idx+1:])
	}
	return w, h, nil
}

func ptr[T any](v T) *T { return &v }

// discard silences the flag package's default error/usage writer; Parse returns
// errors itself and app/main print usage.
type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
