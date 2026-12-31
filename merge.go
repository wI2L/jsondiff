package jsondiff

import (
	"bytes"
	"encoding/json"
)

// MergePatch returns a JSON Merge Patch (RFC 7386)
// of the differences between the JSON representations
// of the given values. Numbers are compared by their JSON representation
// without converting them to float64.
func MergePatch(src, tgt any) ([]byte, error) {
	opts := options{
		marshal:   json.Marshal,
		unmarshal: unmarshalMergePatch,
	}
	si, _, err := marshalUnmarshal(src, opts)
	if err != nil {
		return nil, err
	}
	ti, _, err := marshalUnmarshal(tgt, opts)
	if err != nil {
		return nil, err
	}
	return json.Marshal(mergePatch(si, ti))
}

// MergePatchJSON returns a JSON Merge Patch (RFC 7386) describing the
// changes from src to tgt. Numbers are compared by their JSON representation,
// so 1 and 1.0 can produce a change.
func MergePatchJSON(src, tgt []byte) ([]byte, error) {
	var si, ti any
	if err := unmarshalMergePatch(src, &si); err != nil {
		return nil, err
	}
	if err := unmarshalMergePatch(tgt, &ti); err != nil {
		return nil, err
	}
	return json.Marshal(mergePatch(si, ti))
}

func unmarshalMergePatch(data []byte, v any) error {
	// Decode reads just one value. Keep Unmarshal's syntax errors for
	// invalid documents, including data after the first value.
	if !json.Valid(data) {
		return json.Unmarshal(data, v)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return dec.Decode(v)
}

func mergePatch(src, tgt any) any {
	if src == nil || tgt == nil {
		return tgt
	}
	// If the target is not of the same type as the source,
	// or both are not objects, the patch replaces the entire
	// source with the target.
	// https://datatracker.ietf.org/doc/html/rfc7386#section-2
	if jsonTypeSwitch(src) != jsonObject || jsonTypeSwitch(tgt) != jsonObject {
		return tgt
	}
	sm := src.(map[string]any)
	tm := tgt.(map[string]any)

	cmpSet := make(map[string]uint8, max(len(sm), len(tm)))

	for k := range sm {
		cmpSet[k] |= 1 << 0
	}
	for k := range tm {
		cmpSet[k] |= 1 << 1
	}
	keys := make([]string, 0, len(cmpSet))
	for k := range cmpSet {
		keys = append(keys, k)
	}
	sortStrings(keys)

	patch := make(map[string]any, len(sm))

	for _, k := range keys {
		v := cmpSet[k]
		inOld := v&(1<<0) != 0
		inNew := v&(1<<1) != 0

		switch {
		case inOld && inNew:
			if !deepEqual(sm[k], tm[k]) {
				patch[k] = mergePatch(sm[k], tm[k])
			}
		case inOld:
			// Null values in the merge patch are given
			// special meaning to indicate the removal
			// of existing values in the target.
			// https://datatracker.ietf.org/doc/html/rfc7386#section-1
			patch[k] = nil
		case inNew:
			patch[k] = tm[k]
		}
	}
	return patch
}
