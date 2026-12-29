// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

//go:embed config.schema.json
var schemaJSON []byte

// SchemaJSON returns the vendored protocol config schema.
func SchemaJSON() []byte {
	out := make([]byte, len(schemaJSON))
	copy(out, schemaJSON)
	return out
}

var (
	schemaOnce sync.Once
	compiled   *jsonschema.Schema
	compileErr error
)

func schema() (*jsonschema.Schema, error) {
	schemaOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
		if err != nil {
			compileErr = fmt.Errorf("config schema: %w", err)
			return
		}
		c := jsonschema.NewCompiler()
		if err := c.AddResource("config.schema.json", doc); err != nil {
			compileErr = fmt.Errorf("config schema: %w", err)
			return
		}
		compiled, compileErr = c.Compile("config.schema.json")
	})
	return compiled, compileErr
}

func validateSchema(instance any) Issues {
	sch, err := schema()
	if err != nil {
		return Issues{issue(msgcode.InvalidConfig, "$", err.Error())}
	}
	err = sch.Validate(instance)
	if err == nil {
		return nil
	}
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return Issues{issue(msgcode.InvalidConfig, "$", err.Error())}
	}
	var out Issues
	collectSchemaIssues(ve, &out)
	if len(out) == 0 {
		out = append(out, issue(msgcode.InvalidConfig, jsonPath(ve.InstanceLocation), ve.Error()))
	}
	return out
}

func collectSchemaIssues(ve *jsonschema.ValidationError, out *Issues) {
	if ve == nil {
		return
	}
	if len(ve.Causes) == 0 {
		*out = append(*out, schemaIssue(ve))
		return
	}
	for _, cause := range ve.Causes {
		collectSchemaIssues(cause, out)
	}
}

func schemaIssue(ve *jsonschema.ValidationError) Issue {
	path := jsonPath(ve.InstanceLocation)
	reason := ve.Error()
	kind := ""
	if ve.ErrorKind != nil {
		kp := ve.ErrorKind.KeywordPath()
		if len(kp) > 0 {
			kind = kp[len(kp)-1]
		}
	}
	if kind == "additionalProperties" || strings.Contains(reason, "additional properties") {
		key := unknownKey(reason, path)
		return issue(msgcode.UnknownConfigField, key, "unknown config field")
	}
	if path == "api.history" || strings.HasPrefix(path, "api.history.") {
		if kind == "not" || strings.Contains(reason, "'not' failed") {
			return issue(msgcode.HistoryWindowAndMemoryCap, "api.history", "history window and memory cap both set")
		}
	}
	if strings.Contains(path, "api.tls") && (strings.Contains(path, "cert_file") || strings.Contains(path, "key_file") || kind == "minLength" || kind == "required") {
		return issue(msgcode.TlsCertKeyMismatch, "api.tls", "TLS cert and key must both be set or both empty")
	}
	if kind == "pattern" || strings.Contains(reason, "does not match pattern") {
		return issue(msgcode.InvalidAddress, path, reason)
	}
	return issue(msgcode.InvalidConfig, path, reason)
}

func unknownKey(reason, path string) string {
	// jsonschema messages look like:
	//   at '/endpoints/0': additional properties 'interval', 'packet_size' not allowed
	const marker = "additional properties "
	i := strings.Index(reason, marker)
	if i < 0 {
		const singular = "additional property "
		i = strings.Index(reason, singular)
		if i < 0 {
			return path
		}
		reason = reason[i+len(singular):]
	} else {
		reason = reason[i+len(marker):]
	}
	reason = strings.TrimSuffix(reason, " not allowed")
	parts := strings.Split(reason, ", ")
	names := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, "'")
		if p != "" {
			names = append(names, p)
		}
	}
	if len(names) == 0 {
		return path
	}
	name := strings.Join(names, ",")
	if path == "$" || path == "" {
		return name
	}
	return path + "." + name
}

func jsonPath(loc []string) string {
	if len(loc) == 0 {
		return "$"
	}
	var b strings.Builder
	for i, p := range loc {
		if isIndex(p) {
			b.WriteByte('[')
			b.WriteString(p)
			b.WriteByte(']')
			continue
		}
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(p)
	}
	return b.String()
}

func isIndex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
