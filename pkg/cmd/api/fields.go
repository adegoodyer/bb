package api

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// field is one -f (raw string) or -F (typed) flag, in command-line order.
type field struct {
	raw   bool
	value string
}

type fieldList struct {
	fields *[]field
	raw    bool
}

func (l fieldList) String() string { return "" }
func (l fieldList) Type() string   { return "key=value" }
func (l fieldList) Set(v string) error {
	*l.fields = append(*l.fields, field{raw: l.raw, value: v})
	return nil
}

type paramPair struct {
	key   string
	value any
}

// parseFields resolves -F magic values: true, false, null, integers, @file and @- (stdin).
func parseFields(fields []field, stdin io.Reader) ([]paramPair, error) {
	var out []paramPair
	for _, f := range fields {
		key, val, ok := strings.Cut(f.value, "=")
		if !ok {
			return nil, fmt.Errorf("field %q requires a value separated by an '=' sign", f.value)
		}
		if f.raw {
			out = append(out, paramPair{key, val})
			continue
		}
		v, err := magicValue(val, stdin)
		if err != nil {
			return nil, fmt.Errorf("error parsing %q value: %w", key, err)
		}
		out = append(out, paramPair{key, v})
	}
	return out, nil
}

func magicValue(v string, stdin io.Reader) (any, error) {
	switch v {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n, nil
	}
	if path, ok := strings.CutPrefix(v, "@"); ok {
		var b []byte
		var err error
		if path == "-" {
			b, err = io.ReadAll(stdin)
		} else {
			b, err = os.ReadFile(path)
		}
		return string(b), err
	}
	return v, nil
}

// buildBody nests `a[b][c]=v` into objects and `a[]=v` / `a[][k]=v` into arrays, as gh does.
func buildBody(params []paramPair) (map[string]any, error) {
	root := map[string]any{}
	for _, p := range params {
		path, err := splitKey(p.key)
		if err != nil {
			return nil, err
		}
		if err := setPath(root, path, p.value); err != nil {
			return nil, fmt.Errorf("invalid key %q: %w", p.key, err)
		}
	}
	return root, nil
}

// splitKey turns "a[b][]" into ["a", "b", ""].
func splitKey(key string) ([]string, error) {
	name, rest, _ := strings.Cut(key, "[")
	parts := []string{name}
	if rest == "" {
		return parts, nil
	}
	rest = "[" + rest
	for rest != "" {
		if rest[0] != '[' {
			return nil, fmt.Errorf("invalid key %q", key)
		}
		end := strings.IndexByte(rest, ']')
		if end < 0 {
			return nil, fmt.Errorf("invalid key %q", key)
		}
		parts = append(parts, rest[1:end])
		rest = rest[end+1:]
	}
	return parts, nil
}

func setPath(obj map[string]any, path []string, value any) error {
	key := path[0]
	if len(path) == 1 {
		obj[key] = value
		return nil
	}
	if path[1] == "" {
		arr, _ := obj[key].([]any)
		if len(path) == 2 {
			obj[key] = append(arr, value)
			return nil
		}
		// a[][k]=v: fill the last object unless it already has k, else start a new one.
		var last map[string]any
		if n := len(arr); n > 0 {
			last, _ = arr[n-1].(map[string]any)
		}
		if last == nil || hasPath(last, path[2:]) {
			last = map[string]any{}
			arr = append(arr, last)
		}
		obj[key] = arr
		return setPath(last, path[2:], value)
	}
	child, ok := obj[key].(map[string]any)
	if !ok {
		if obj[key] != nil {
			return fmt.Errorf("%q is not an object", key)
		}
		child = map[string]any{}
		obj[key] = child
	}
	return setPath(child, path[1:], value)
}

func hasPath(obj map[string]any, path []string) bool {
	v, ok := obj[path[0]]
	if !ok || len(path) == 1 {
		return ok
	}
	child, isObj := v.(map[string]any)
	return isObj && hasPath(child, path[1:])
}
