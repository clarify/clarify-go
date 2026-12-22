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

package clarify_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/fields"
	"github.com/clarify/clarify-go/jsonrpc"
	"github.com/clarify/clarify-go/views"
)

func TestDataMethodIssues(t *testing.T) {
	const data = `"data":{"times":["2026-01-01T00:00:00Z"],"series":{"a":[1]}}`

	type testCase struct {
		meta   string
		expect clarify.PathErrors
	}

	check := func(t *testing.T, tc testCase, res *views.Selection[views.DataFrame, views.DataFrameInclude], err error) {
		t.Helper()

		if tc.expect == nil {
			if err != nil {
				t.Errorf("Do returns an error: %v", err)
			}
			return
		}
		if !errors.Is(err, clarify.ErrPartialResult) {
			t.Errorf("Unexpected error:\n got: %v\nwant: %v", err, clarify.ErrPartialResult)
		}
		var got clarify.PathErrors
		if !errors.As(err, &got) || !reflect.DeepEqual(got, tc.expect) {
			t.Errorf("Unexpected path errors:\n got: %v\nwant: %v", got, tc.expect)
		}
		if res == nil || len(res.Data["a"]) != 1 {
			t.Errorf("Expected the partial result to hold data, got: %+v", res)
		}
	}

	test := func(tc testCase) func(t *testing.T) {
		return func(t *testing.T) {
			resp := mockRPCResponse{rawResult: json.RawMessage(`{"meta":{` + tc.meta + `},` + data + `}`)}
			c := clarify.NewClient("c1", mockRPCHandler{
				"clarify.evaluate":  resp,
				"clarify.dataframe": resp,
			})
			ctx := context.Background()

			evalRes, err := c.Clarify().Evaluate(fields.Data()).Do(ctx)
			check(t, tc, evalRes, err)
			dfRes, err := c.Clarify().DataFrame(fields.Query(), fields.Data()).Include("item").Do(ctx)
			check(t, tc, dfRes, err)
		}
	}

	t.Run("no issues", test(testCase{meta: `"total":1`}))
	t.Run("issues", test(testCase{
		meta:   `"total":1,"issues":{"items.0":["not found","id is not a valid XID"]}`,
		expect: clarify.PathErrors{"items.0": {"not found", "id is not a valid XID"}},
	}))
	t.Run("path errors", test(testCase{
		meta: `"total":1,"pathErrors":[{"path":"items.0","error":"not found"},` +
			`{"path":"items.0","error":"id is not a valid XID"}]`,
		expect: clarify.PathErrors{"items.0": {"not found", "id is not a valid XID"}},
	}))
}

// includeHandler formats included items as the server does, based on the
// requested format.
type includeHandler struct{}

func (includeHandler) Do(ctx context.Context, req jsonrpc.Request, result any) error {
	data, err := json.Marshal(req.Params)
	if err != nil {
		return err
	}
	var params struct {
		Format views.SelectionFormat `json:"format"`
	}
	if err := json.Unmarshal(data, &params); err != nil {
		return err
	}
	dataFrame, included := `{"times":[],"series":{}}`, `[{"type":"items","id":"i1"}]`
	if params.Format.DataAsArray {
		dataFrame = `[` + dataFrame + `]`
	}
	if params.Format.GroupIncludedByType {
		included = `{"items":` + included + `}`
	}
	return mockRPCHandler{"clarify.evaluate": {
		rawResult: json.RawMessage(`{"meta":{"total":1},"data":` + dataFrame + `,"included":` + included + `}`),
	}}.Do(ctx, req, result)
}

func TestEvaluateInclude(t *testing.T) {
	test := func(req clarify.EvaluateRequest) func(t *testing.T) {
		return func(t *testing.T) {
			res, err := req.Include("items").Do(context.Background())
			if err != nil {
				t.Fatalf("Do returns an error: %v", err)
			}
			if len(res.Included.Items) != 1 || res.Included.Items[0].ID != "i1" {
				t.Errorf("Unexpected included items: %+v", res.Included.Items)
			}
		}
	}

	req := clarify.NewClient("c1", includeHandler{}).Clarify().Evaluate(fields.Data())
	t.Run("default format", test(req))
	t.Run("custom format", test(req.Format(views.SelectionFormat{DataAsArray: true})))
}
