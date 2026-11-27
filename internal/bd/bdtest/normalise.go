package bdtest

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// recordedTime is the time every timestamp in a recording is set to. bd stamps
// Issues with the wall clock and has no way to fix it, so recordings carry no
// real times: code under test cannot rely on bd's times or on their order.
const recordedTime = "2026-01-01T00:00:00Z"

// normaliser rewrites the JSON bd prints so that recording the same seed twice
// gives identical recordings. Output that is not JSON is left as it is.
//
//	"..._at" timestamps -> recordedTime
//	"revision"          -> "0" (it changes on every run)
//	beads paths         -> recordedRoot followed by the repository's
//	                       directory and the rest of the path: the throwaway
//	                       directory the seed lives in differs on every run
//	UUIDs               -> 00000000-0000-0000-0000-000000000001, ...2, ...,
//	                       numbered by first appearance across one recording
//	                       session, so the same UUID maps the same everywhere
//	arrays of Issues    -> sorted by id: bd's order among Issues created in
//	                       the same second varies between runs
//	arrays of edges     -> sorted by depends_on_id, then type, for the same
//	                       reason
//
// Object keys keep bd's order.
type normaliser struct {
	uuids map[string]string
}

func newNormaliser() *normaliser {
	return &normaliser{uuids: map[string]string{}}
}

// recordedRoot replaces the directories above the repository in every path
// into a beads directory that a recording holds.
const recordedRoot = "/recorded"

// beadsPath matches an absolute path into a beads directory, capturing the
// repository's directory and what follows it.
var beadsPath = regexp.MustCompile(`^/.*?(/[^/]+/\.beads(?:/.*)?)$`)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// output returns out normalised, or out unchanged when it is not JSON.
func (n *normaliser) output(out []byte) ([]byte, error) {
	if !json.Valid(out) {
		return out, nil
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	v, err := decodeOrdered(dec)
	if err != nil {
		return nil, fmt.Errorf("decoding bd output: %w", err)
	}
	v = n.value("", v)
	compact, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encoding normalised bd output: %w", err)
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, compact, "", "  "); err != nil {
		return nil, fmt.Errorf("indenting normalised bd output: %w", err)
	}
	indented.WriteByte('\n')
	return indented.Bytes(), nil
}

func (n *normaliser) value(key string, v any) any {
	switch v := v.(type) {
	case object:
		for i := range v {
			v[i].value = n.value(v[i].key, v[i].value)
		}
		return v
	case []any:
		for i := range v {
			v[i] = n.value("", v[i])
		}
		sortRecords(v)
		return v
	case string:
		switch {
		case strings.HasSuffix(key, "_at") && v != "":
			return recordedTime
		case key == "revision":
			return "0"
		case uuidPattern.MatchString(v):
			return n.uuid(v)
		case beadsPath.MatchString(v):
			return recordedRoot + beadsPath.FindStringSubmatch(v)[1]
		}
	}
	return v
}

func (n *normaliser) uuid(u string) string {
	if fixed, ok := n.uuids[u]; ok {
		return fixed
	}
	fixed := fmt.Sprintf("00000000-0000-0000-0000-%012d", len(n.uuids)+1)
	n.uuids[u] = fixed
	return fixed
}

// sortRecords sorts an array of Issues by id, or an array of dependency edges
// by depends_on_id then type. Any other array keeps bd's order.
func sortRecords(arr []any) {
	for _, keys := range [][]string{{"id"}, {"depends_on_id", "type"}} {
		if !allObjectsHave(arr, keys[0]) {
			continue
		}
		slices.SortStableFunc(arr, func(a, b any) int {
			for _, k := range keys {
				if c := cmp.Compare(a.(object).str(k), b.(object).str(k)); c != 0 {
					return c
				}
			}
			return 0
		})
		return
	}
}

func allObjectsHave(arr []any, key string) bool {
	for _, el := range arr {
		obj, ok := el.(object)
		if !ok {
			return false
		}
		if _, ok := obj.get(key).(string); !ok {
			return false
		}
		// Comments carry UUID ids; bd orders them by time, which the seed keeps distinct.
		if key == "id" && uuidPattern.MatchString(obj.str(key)) {
			return false
		}
	}
	return len(arr) > 0
}

// object is a JSON object that keeps its keys in the order bd printed them.
type object []member

type member struct {
	key   string
	value any
}

func (o object) get(key string) any {
	for _, m := range o {
		if m.key == key {
			return m.value
		}
	}
	return nil
}

func (o object) str(key string) string {
	s, _ := o.get(key).(string)
	return s
}

// MarshalJSON writes o's members in order.
func (o object) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(m.value)
		if err != nil {
			return nil, err
		}
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// decodeOrdered decodes the next JSON value from dec, objects as object.
func decodeOrdered(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		obj := object{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			val, err := decodeOrdered(dec)
			if err != nil {
				return nil, err
			}
			obj = append(obj, member{key: keyTok.(string), value: val})
		}
		_, err := dec.Token() // '}'
		return obj, err
	case json.Delim('['):
		arr := []any{}
		for dec.More() {
			val, err := decodeOrdered(dec)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		_, err := dec.Token() // ']'
		return arr, err
	default:
		return tok, nil
	}
}
