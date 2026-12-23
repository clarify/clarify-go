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
	"strings"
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

// recordHandler records the last request, and returns an empty result.
type recordHandler struct {
	req jsonrpc.Request
}

func (h *recordHandler) Do(ctx context.Context, req jsonrpc.Request, result any) error {
	h.req = req
	return nil
}

func TestRequests(t *testing.T) {
	const (
		arrayFormat = `"format":{"dataAsArray":true,"groupIncludedByType":true}`
		dataFormat  = `"format":{"dataAsArray":false,"groupIncludedByType":true}`
		data        = `"data":{"filter":{"series":{},"times":{"$gte":"0001-01-01T00:00:00Z","$lt":"0001-01-01T00:00:00Z"}}}`
		query       = `"query":{"filter":{},"limit":10,"skip":0,"total":false}`
	)
	ctx := context.Background()
	q := fields.Query().Limit(10)
	signals := map[string]views.SignalSave{}
	items := map[string]views.ItemSave{}

	type testCase struct {
		version string // Default: 1.2.
		method  string
		params  string
		// do holds one function per name for the same request.
		do map[string]func(c *clarify.Client) error
	}

	test := func(tc testCase) func(t *testing.T) {
		if tc.version == "" {
			tc.version = "1.2"
		}
		return func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(tc.params), &want); err != nil {
				t.Fatalf("Bad test case: %v", err)
			}
			for name, do := range tc.do {
				var h recordHandler
				if err := do(clarify.NewClient("c1", &h)); err != nil {
					t.Errorf("%s returns an error: %v", name, err)
				}
				if h.req.Method != tc.method {
					t.Errorf("%s: unexpected method:\n got: %s\nwant: %s", name, h.req.Method, tc.method)
				}
				if h.req.APIVersion != tc.version {
					t.Errorf("%s: unexpected API version:\n got: %s\nwant: %s", name, h.req.APIVersion, tc.version)
				}
				data, err := json.Marshal(h.req.Params)
				if err != nil {
					t.Fatalf("%s: json.Marshal returns an error: %v", name, err)
				}
				var got map[string]any
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatalf("%s: json.Unmarshal returns an error: %v", name, err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s: unexpected params:\n got: %s\nwant: %s", name, data, tc.params)
				}
			}
		}
	}

	t.Run("insert", test(testCase{
		method: "integration.insert",
		params: `{"integration":"c1","data":{"times":[],"series":{}}}`,
		do: map[string]func(c *clarify.Client) error{
			"Insert": func(c *clarify.Client) error {
				_, err := c.Insert(views.DataFrame{}).Do(ctx)
				return err
			},
			"Integration.Insert": func(c *clarify.Client) error {
				_, err := c.Integration().Insert(views.DataFrame{}).Do(ctx)
				return err
			},
		},
	}))
	t.Run("save signals", test(testCase{
		method: "integration.signals.save",
		params: `{"integration":"c1","signalsByInput":{}}`,
		do: map[string]func(c *clarify.Client) error{
			"Integration.Signals.Save": func(c *clarify.Client) error {
				_, err := c.Integration().Signals.Save(signals).Do(ctx)
				return err
			},
			"SaveSignals": func(c *clarify.Client) error {
				_, err := c.SaveSignals(signals).Do(ctx)
				return err
			},
			"Integration.SaveSignals": func(c *clarify.Client) error {
				_, err := c.Integration().SaveSignals(signals).Do(ctx)
				return err
			},
		},
	}))
	t.Run("save signals with options", test(testCase{
		method: "integration.signals.save",
		params: `{"integration":"c1","signalsByInput":{},"createOnly":true,"dryRun":true}`,
		do: map[string]func(c *clarify.Client) error{
			"Integration.Signals.Save": func(c *clarify.Client) error {
				_, err := c.Integration().Signals.Save(signals).CreateOnly(true).DryRun(true).Do(ctx)
				return err
			},
		},
	}))
	t.Run("select signals", test(testCase{
		method: "admin.signals.select",
		params: `{"integration":"c2","include":["item"],` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Signals.Select": func(c *clarify.Client) error {
				_, err := c.Admin().Signals.Select("c2", q).Include("item").Do(ctx)
				return err
			},
			"Admin.SelectSignals": func(c *clarify.Client) error {
				_, err := c.Admin().SelectSignals("c2", q).Include("item").Do(ctx)
				return err
			},
		},
	}))
	t.Run("publish signals", test(testCase{
		method: "admin.signals.publish",
		params: `{"integration":"c2","itemsBySignal":{}}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Signals.Publish": func(c *clarify.Client) error {
				_, err := c.Admin().Signals.Publish("c2", items).Do(ctx)
				return err
			},
			"Admin.PublishSignals": func(c *clarify.Client) error {
				_, err := c.Admin().PublishSignals("c2", items).Do(ctx)
				return err
			},
		},
	}))
	t.Run("publish signals with options", test(testCase{
		method: "admin.signals.publish",
		params: `{"integration":"c2","itemsBySignal":{},"createOnly":true,"dryRun":true}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Signals.Publish": func(c *clarify.Client) error {
				_, err := c.Admin().Signals.Publish("c2", items).CreateOnly(true).DryRun(true).Do(ctx)
				return err
			},
		},
	}))
	t.Run("connect signals", test(testCase{
		method: "admin.signals.connect",
		params: `{"integration":"c2","item":"i1","include":["item"],"dryRun":true,` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Signals.Connect": func(c *clarify.Client) error {
				_, err := c.Admin().Signals.Connect("c2", "i1", q).Include("item").DryRun(true).Do(ctx)
				return err
			},
		},
	}))
	t.Run("disconnect signals", test(testCase{
		method: "admin.signals.disconnect",
		params: `{"integration":"c2","include":["item"],"dryRun":true,` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Signals.Disconnect": func(c *clarify.Client) error {
				_, err := c.Admin().Signals.Disconnect("c2", q).Include("item").DryRun(true).Do(ctx)
				return err
			},
		},
	}))
	t.Run("select admin items", test(testCase{
		method: "admin.items.select",
		params: `{"include":["signals"],` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Items.Select": func(c *clarify.Client) error {
				_, err := c.Admin().Items.Select(q).Include("signals").Do(ctx)
				return err
			},
		},
	}))
	t.Run("select integrations", test(testCase{
		method: "admin.integrations.select",
		params: `{"include":["signals"],` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Admin.Integrations.Select": func(c *clarify.Client) error {
				_, err := c.Admin().Integrations.Select(q).Include("signals").Do(ctx)
				return err
			},
		},
	}))
	t.Run("select items", test(testCase{
		method: "clarify.items.select",
		params: `{"include":["organization"],` + query + `,` + arrayFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Clarify.Items.Select": func(c *clarify.Client) error {
				_, err := c.Clarify().Items.Select(q).Include("organization").Do(ctx)
				return err
			},
			"Clarify.SelectItems": func(c *clarify.Client) error {
				_, err := c.Clarify().SelectItems(q).Include("organization").Do(ctx)
				return err
			},
		},
	}))
	t.Run("data frame", test(testCase{
		method: "clarify.dataFrame",
		params: `{"include":["item"],` + query + `,` + data + `,` + dataFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Clarify.DataFrame": func(c *clarify.Client) error {
				_, err := c.Clarify().DataFrame(q, fields.Data()).Include("item").Do(ctx)
				return err
			},
		},
	}))
	t.Run("evaluate", test(testCase{
		method: "clarify.evaluate",
		params: `{"include":["items"],"items":[{"alias":"i1","id":"a","engUnit":"s"}],` +
			`"groups":[{"alias":"g1","filter":{"id":{"$in":["a"]}}}],` +
			`"calculations":[{"alias":"c1","formula":"i1+g1"}],` + data + `,` + dataFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Clarify.Evaluate": func(c *clarify.Client) error {
				_, err := c.Clarify().Evaluate(fields.Data()).
					Items(fields.EvaluateItem{Alias: "i1", ID: "a", EngUnit: "s"}).
					Groups(fields.EvaluateGroup{Alias: "g1", Filter: fields.And(fields.CompareField("id", fields.Equal("a")))}).
					Calculations(fields.Calculation{Alias: "c1", Formula: "i1+g1"}).
					Include("items").
					Do(ctx)
				return err
			},
		},
	}))
	t.Run("evaluate with group query", test(testCase{
		version: "1.2alpha1",
		method:  "clarify.evaluate",
		params: `{"include":[],"items":[{"alias":"i1","id":"a"}],` +
			`"groups":[{"alias":"g1",` + query + `}],"calculations":[],` + data + `,` + dataFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Clarify.Evaluate": func(c *clarify.Client) error {
				_, err := c.Clarify().Evaluate(fields.Data()).
					Items(fields.EvaluateItem{Alias: "i1", ID: "a"}).
					Groups(fields.EvaluateGroup{Alias: "g1", Query: q}).
					Calculations().
					Do(ctx)
				return err
			},
		},
	}))
	matchAll := func(g0 fields.EvaluateGroup) func(c *clarify.Client) error {
		return func(c *clarify.Client) error {
			_, err := c.Clarify().Evaluate(fields.Data()).Groups(g0, fields.EvaluateGroup{Alias: "g1", Query: q}).Do(ctx)
			return err
		}
	}
	t.Run("evaluate with match-all group and group query", test(testCase{
		version: "1.2alpha1",
		method:  "clarify.evaluate",
		params: `{"include":[],"items":null,"groups":[` +
			`{"alias":"g0","query":{"filter":{},"limit":50,"skip":0,"total":false}},{"alias":"g1",` + query + `}` +
			`],"calculations":null,` + data + `,` + dataFormat + `}`,
		do: map[string]func(c *clarify.Client) error{
			"Query":  matchAll(fields.EvaluateGroup{Alias: "g0", Query: fields.Query()}),
			"Filter": matchAll(fields.EvaluateGroup{Alias: "g0", Filter: fields.FilterAll()}),
		},
	}))
}

func TestEvaluateMixedVersions(t *testing.T) {
	filter := fields.And(fields.CompareField("id", fields.Equal("a")))
	base := func(c *clarify.Client) clarify.EvaluateRequest {
		return c.Clarify().Evaluate(fields.Data()).Groups(
			fields.EvaluateGroup{Alias: "g0"},
			fields.EvaluateGroup{Alias: "g1", Query: fields.Query().Where(filter)},
		)
	}

	test := func(extend func(clarify.EvaluateRequest) clarify.EvaluateRequest) func(t *testing.T) {
		return func(t *testing.T) {
			var h recordHandler
			res, err := extend(base(clarify.NewClient("c1", &h))).Do(context.Background())
			if !errors.Is(err, clarify.ErrBadRequest) {
				t.Errorf("Unexpected error:\n got: %v\nwant: %v", err, clarify.ErrBadRequest)
			}
			if want := "groups[1].Query is deprecated"; err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Unexpected error text:\n got: %v\nwant: %s", err, want)
			}
			if res != nil {
				t.Errorf("Expected no result, got: %+v", res)
			}
			if h.req.Method != "" {
				t.Errorf("Expected no request, got: %+v", h.req)
			}
		}
	}

	t.Run("same group", test(func(req clarify.EvaluateRequest) clarify.EvaluateRequest {
		return req.Groups(fields.EvaluateGroup{Alias: "g2", Query: fields.Query().Where(filter), Filter: filter})
	}))
	t.Run("other group", test(func(req clarify.EvaluateRequest) clarify.EvaluateRequest {
		return req.Groups(fields.EvaluateGroup{Alias: "g2", Filter: filter})
	}))
	t.Run("group engUnit", test(func(req clarify.EvaluateRequest) clarify.EvaluateRequest {
		return req.Groups(fields.EvaluateGroup{Alias: "g2", Query: fields.Query().Where(filter), EngUnit: "s"})
	}))
	t.Run("item engUnit", test(func(req clarify.EvaluateRequest) clarify.EvaluateRequest {
		return req.Items(fields.EvaluateItem{Alias: "i1", ID: "a", EngUnit: "s"})
	}))
	t.Run("calculation engUnit", test(func(req clarify.EvaluateRequest) clarify.EvaluateRequest {
		return req.Calculations(fields.Calculation{Alias: "c1", Formula: "g1", EngUnit: "s"})
	}))
}
