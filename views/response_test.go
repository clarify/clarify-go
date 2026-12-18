// Copyright 2026 Searis AS
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package views_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/clarify/clarify-go/views"
)

// decodeStrict decodes data into v, and rejects unknown fields. The RPC
// handler decodes responses this way, so an unknown field fails the call.
func decodeStrict(t *testing.T, data string, v any) {
	t.Helper()

	dec := json.NewDecoder(bytes.NewReader([]byte(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("Decode returns an error: %v", err)
	}
}

func TestSelectionMetaDecode(t *testing.T) {
	type testCase struct {
		data   string
		expect views.SelectionMeta
	}

	test := func(tc testCase) func(t *testing.T) {
		return func(t *testing.T) {
			var meta views.SelectionMeta
			decodeStrict(t, tc.data, &meta)

			if !reflect.DeepEqual(meta, tc.expect) {
				t.Errorf("Unexpected meta:\n got: %+v\nwant: %+v", meta, tc.expect)
			}
		}
	}

	t.Run("api v1.1 format", test(testCase{
		data: `{"total":1,"format":{"dataAsArray":true,"groupIncludedByType":true}}`,
		expect: views.SelectionMeta{
			Total: 1,
			Format: views.SelectionFormat{
				DataAsArray:         true,
				GroupIncludedByType: true,
			},
		},
	}))

	t.Run("api v1.2 format", test(testCase{
		data: `{"total":1,"format":{"dataAsArray":false,"groupIncludedByType":true,` +
			`"flattenResourceFields":false,"includeResourceHashFields":true,` +
			`"usePathErrors":false}}`,
		expect: views.SelectionMeta{
			Total: 1,
			Format: views.SelectionFormat{
				GroupIncludedByType:       true,
				IncludeResourceHashFields: true,
			},
		},
	}))

	t.Run("issues", test(testCase{
		data: `{"total":1,"format":{"dataAsArray":false,"groupIncludedByType":false},` +
			`"issues":{"calculations.0":["unknown parameter a","bad formula"]}}`,
		expect: views.SelectionMeta{
			Total: 1,
			Issues: map[string][]string{
				"calculations.0": {"unknown parameter a", "bad formula"},
			},
		},
	}))

	t.Run("path errors", test(testCase{
		data: `{"total":1,"format":{"dataAsArray":false,"groupIncludedByType":false},` +
			`"pathErrors":[{"path":"/items/0","error":"not found"},` +
			`{"path":"/items/0","error":"id is not a valid XID"}]}`,
		expect: views.SelectionMeta{
			Total: 1,
			PathErrors: []views.PathError{
				{Path: "/items/0", Error: "not found"},
				{Path: "/items/0", Error: "id is not a valid XID"},
			},
		},
	}))
}

func TestSelectionFormatMarshalOmitsUnsetFields(t *testing.T) {
	// The server defaults includeResourceHashFields to true. An explicit
	// false would drop the resource hash meta fields, so the zero value must
	// not reach the wire.
	const expect = `{"dataAsArray":true,"groupIncludedByType":true}`

	data, err := json.Marshal(views.SelectionFormat{
		DataAsArray:         true,
		GroupIncludedByType: true,
	})
	if err != nil {
		t.Fatalf("Marshal returns an error: %v", err)
	}
	if got := string(data); got != expect {
		t.Errorf("Unexpected JSON:\n got: %s\nwant: %s", got, expect)
	}
}
