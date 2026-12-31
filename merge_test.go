package jsondiff

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_mergePatch(t *testing.T) {
	type testcase struct {
		Name string `json:"name"`
		B    any    `json:"before"`
		A    any    `json:"after"`
		P    any    `json:"patch"`
	}
	for _, testFile := range []string{
		"testdata/tests/mergepatch/rfc.json",
		"testdata/tests/mergepatch/array.json",
		"testdata/tests/mergepatch/object.json",
	} {
		name := strings.TrimSuffix(filepath.Base(testFile), filepath.Ext(testFile))

		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(testFile)
			if err != nil {
				t.Fatal(err)
			}
			var cases []testcase
			if err := json.Unmarshal(b, &cases); err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				t.Run(tc.Name, func(t *testing.T) {
					patch := mergePatch(tc.B, tc.A)
					if !deepEqual(tc.P, patch) {
						t.Errorf("got %v, want %v", patch, tc.P)
						t.Logf("source: %v", tc.B)
						t.Logf("target %v", tc.A)
					}
				})
			}
		})
	}
}

func Test_mergePatch_nullTarget(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		tgt  string
		want string
	}{
		{"rfc #11", `{"a":"foo"}`, `null`, `null`},
		{"rfc #12", `{"a":"foo"}`, `"bar"`, `"bar"`},
		{"null to null", `null`, `null`, `null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patch, err := MergePatchJSON([]byte(tc.src), []byte(tc.tgt))
			if err != nil {
				t.Fatal(err)
			}
			if string(patch) != tc.want {
				t.Errorf("got %q, want %q", string(patch), tc.want)
			}
		})
	}
}

func TestMergePatchLargeIntegers(t *testing.T) {
	const want = `{"id":9007199254740993}`
	patch, err := MergePatch(
		map[string]int64{"id": 9007199254740992, "parent": 9007199254740995},
		map[string]int64{"id": 9007199254740993, "parent": 9007199254740995},
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(patch) != want {
		t.Errorf("MergePatch got %s, want %s", patch, want)
	}

	patch, err = MergePatchJSON([]byte(`{}`), []byte(want))
	if err != nil {
		t.Fatal(err)
	}
	if string(patch) != want {
		t.Errorf("MergePatchJSON got %s, want %s", patch, want)
	}
}

func TestMergePatchJSONTrailingData(t *testing.T) {
	doc := []byte(`{}`)
	invalid := []byte(`{} []`)
	if _, err := MergePatchJSON(invalid, doc); err == nil {
		t.Error("accepted trailing data in source")
	}
	if _, err := MergePatchJSON(doc, invalid); err == nil {
		t.Error("accepted trailing data in target")
	}
}
