// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/seanmcadam/octovpn/internal/atomicfile"
	"github.com/seanmcadam/octovpn/internal/cliargs"
	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/priv"
)

const usage = `octovpncfg maintains and validates octovpn JSON config.

Usage:
  octovpncfg init [--site-id N] [--out FILE]
  octovpncfg validate --config FILE
  octovpncfg fmt --config FILE
  octovpncfg show FILE
  octovpncfg set FILE KEY VALUE
  octovpncfg cert --cert FILE --key FILE [--host HOST]...
  octovpncfg check-privileges FILE
  octovpncfg help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "init":
		return cmdInit(args[1:], stdout, stderr)
	case "validate":
		return cmdValidate(args[1:], stderr)
	case "fmt":
		return cmdFmt(args[1:], stdout, stderr)
	case "show":
		return cmdShow(args[1:], stdout, stderr)
	case "set":
		return cmdSet(args[1:], stderr)
	case "cert":
		return cmdCert(args[1:], stderr)
	case "check-privileges":
		return cmdCheckPrivileges(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "octovpncfg: unknown command %q\n", args[0])
		fmt.Fprint(stderr, usage)
		return 2
	}
}

func cmdInit(args []string, stdout, stderr io.Writer) int {
	parsed, help, err := cliargs.Parse(args, []cliargs.Flag{{Name: "site-id"}, {Name: "out"}}, stderr)
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 2
	}
	var siteID uint64
	set := parsed.Has("site-id")
	if set {
		siteID, err = strconv.ParseUint(parsed.Values["site-id"], 10, 32)
		if err != nil {
			fmt.Fprintf(stderr, "octovpncfg: site-id %q is missing, 0, or out of range\n", parsed.Values["site-id"])
			return 2
		}
	}
	id := uint32(siteID)
	if set {
		if siteID == 0 {
			fmt.Fprintf(stderr, "octovpncfg: site-id %d is missing, 0, or out of range\n", siteID)
			return 2
		}
	} else {
		var err error
		id, err = config.RandomSiteID()
		if err != nil {
			fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
			return 1
		}
	}
	doc := config.MinimalSiteID(id)
	if out := parsed.Values["out"]; out != "" {
		if err := atomicfile.Write(out, doc, 0o644); err != nil {
			fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
			return 1
		}
		return 0
	}
	_, _ = stdout.Write(doc)
	return 0
}

func configFlag(args []string, stderr io.Writer) (string, int) {
	parsed, help, err := cliargs.Parse(args, []cliargs.Flag{{Name: "config"}}, stderr)
	if help {
		return "", 0
	}
	if err != nil || parsed.Values["config"] == "" {
		if err != nil {
			fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		} else {
			fmt.Fprintln(stderr, "octovpncfg: --config FILE is required")
		}
		return "", 2
	}
	return parsed.Values["config"], -1
}

func cmdValidate(args []string, stderr io.Writer) int {
	path, code := configFlag(args, stderr)
	if code >= 0 {
		return code
	}
	if _, err := config.Load(path); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	return 0
}

func cmdFmt(args []string, stdout, stderr io.Writer) int {
	path, code := configFlag(args, stderr)
	if code >= 0 {
		if code == 0 {
			fmt.Fprint(stdout, usage)
		}
		return code
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	out, err := config.FormatJSON(raw)
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(out)
	return 0
}

func cmdShow(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "octovpncfg: show requires FILE")
		return 2
	}
	cfg, err := config.LoadEffective(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	out, err := config.MarshalPretty(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(out)
	return 0
}

func cmdSet(args []string, stderr io.Writer) int {
	if len(args) != 3 {
		fmt.Fprintln(stderr, "octovpncfg: set requires FILE KEY VALUE")
		return 2
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	root, ok := doc.(map[string]any)
	if !ok {
		fmt.Fprintln(stderr, "octovpncfg: config root must be an object")
		return 1
	}
	if err := setPath(root, args[1], parseValue(args[2])); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	out, err := config.MarshalPretty(root)
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	if _, err := config.Parse(out); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	if err := atomicfile.Write(args[0], out, 0o644); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	return 0
}

func cmdCheckPrivileges(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "octovpncfg: check-privileges requires FILE")
		return 2
	}
	cfg, err := config.LoadEffective(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	required := priv.RequiredCaps(cfg)
	fmt.Fprintf(stdout, "required: %s\n", formatCaps(required))
	bin, err := findOctovpn()
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		fmt.Fprintln(stderr, "octovpncfg: install octovpn or run: octovpn check-privileges -config FILE")
		return 1
	}
	fmt.Fprintf(stdout, "binary: %s\n", bin)
	cmd := exec.Command(bin, "check-privileges", "-config", args[0])
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = os.Environ()
	if err := cmd.Run(); err != nil {
		return 1
	}
	return 0
}

func formatCaps(caps []priv.Cap) string {
	if len(caps) == 0 {
		return "(none)"
	}
	names := make([]string, len(caps))
	for i, cap := range caps {
		names[i] = cap.Name()
	}
	return strings.Join(names, ",")
}

func findOctovpn() (string, error) {
	self, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(self), "octovpn")
		if isExec(candidate) {
			return candidate, nil
		}
	}
	if p, err := exec.LookPath("octovpn"); err == nil {
		return p, nil
	}
	if isExec("/usr/local/bin/octovpn") {
		return "/usr/local/bin/octovpn", nil
	}
	return "", fmt.Errorf("octovpn binary not found")
}

func isExec(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

func cmdCert(args []string, stderr io.Writer) int {
	parsed, help, err := cliargs.Parse(args, []cliargs.Flag{{Name: "cert"}, {Name: "key"}, {Name: "host"}, {Name: "hosts"}}, stderr)
	if help {
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 2
	}
	certPath, keyPath := parsed.Values["cert"], parsed.Values["key"]
	if certPath == "" || keyPath == "" {
		fmt.Fprintln(stderr, "octovpncfg: cert requires --cert FILE --key FILE")
		return 2
	}
	hostList := append([]string{}, parsed.Hosts...)
	if hosts := parsed.Values["hosts"]; hosts != "" {
		hostList = append(hostList, strings.Split(hosts, ",")...)
	}
	if err := config.WriteSelfSigned(certPath, keyPath, hostList); err != nil {
		fmt.Fprintf(stderr, "octovpncfg: %v\n", err)
		return 1
	}
	return 0
}

func parseValue(s string) any {
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if strings.HasPrefix(s, "[") || strings.HasPrefix(s, "{") {
		var v any
		if err := json.Unmarshal([]byte(s), &v); err == nil {
			return v
		}
	}
	return s
}

func setPath(root map[string]any, key string, value any) error {
	parts := strings.Split(key, ".")
	cur := root
	for i, part := range parts {
		if part == "" {
			return fmt.Errorf("empty path segment in %q", key)
		}
		if i == len(parts)-1 {
			cur[part] = value
			return nil
		}
		next, ok := cur[part]
		if !ok {
			child := map[string]any{}
			cur[part] = child
			cur = child
			continue
		}
		child, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("%s is not an object", strings.Join(parts[:i+1], "."))
		}
		cur = child
	}
	return nil
}
