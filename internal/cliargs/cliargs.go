// SPDX-License-Identifier: GPL-2.0-only

// Package cliargs parses the draft.22 GNU command line.
// Long flags use --flag value or --flag=value. A single-dash spelling of
// a long flag is accepted in this release and reported as deprecated.
package cliargs

import (
	"fmt"
	"io"
	"strings"
)

// Flag describes one accepted option.
type Flag struct {
	Name string
	Bool bool
}

// Result is a parsed argument list.
type Result struct {
	Values map[string]string
	Bools  map[string]bool
	Hosts  []string
	Alias  []string
}

// Parse reads args. help is true when -h or --help appears.
// A usage error is returned for an unknown flag, a missing value, or a
// positional argument.
func Parse(args []string, flags []Flag, stderr io.Writer) (Result, bool, error) {
	known := map[string]Flag{}
	for _, flag := range flags {
		known[flag.Name] = flag
	}
	out := Result{Values: map[string]string{}, Bools: map[string]bool{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" || arg == "--help" {
			return out, true, nil
		}
		if arg == "--" || !strings.HasPrefix(arg, "-") || arg == "-" {
			return out, false, fmt.Errorf("unexpected argument %q", arg)
		}
		alias := strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--")
		body := strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-")
		name, value, hasEq := strings.Cut(body, "=")
		flag, ok := known[name]
		if !ok || name == "" {
			return out, false, fmt.Errorf("unknown flag %q", arg)
		}
		if alias {
			out.Alias = append(out.Alias, name)
			if stderr != nil {
				fmt.Fprintf(stderr, "deprecated flag -%s; use --%s\n", name, name)
			}
		}
		if flag.Bool {
			if hasEq {
				switch value {
				case "true":
					out.Bools[name] = true
				case "false":
					out.Bools[name] = false
				default:
					return out, false, fmt.Errorf("flag --%s wants true or false", name)
				}
			} else {
				out.Bools[name] = true
			}
			continue
		}
		if !hasEq {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return out, false, fmt.Errorf("flag --%s requires a value", name)
			}
			i++
			value = args[i]
		}
		if value == "" {
			return out, false, fmt.Errorf("flag --%s requires a value", name)
		}
		if name == "host" {
			out.Hosts = append(out.Hosts, value)
			continue
		}
		out.Values[name] = value
	}
	return out, false, nil
}

// Has reports whether name was set.
func (r Result) Has(name string) bool {
	if _, ok := r.Values[name]; ok {
		return true
	}
	_, ok := r.Bools[name]
	return ok
}
