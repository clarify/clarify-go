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

package fields_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/clarify/clarify-go/fields"
)

func TestEvaluateParamsJSON(t *testing.T) {
	test := func(v any, expect string) func(t *testing.T) {
		return func(t *testing.T) {
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("json.Marshal returns an error: %v", err)
			}
			var got, want any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("json.Unmarshal returns an error: %v", err)
			}
			if err := json.Unmarshal([]byte(expect), &want); err != nil {
				t.Fatalf("Bad test case: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Unexpected JSON:\n got: %s\nwant: %s", data, expect)
			}
		}
	}

	filter := fields.And(fields.CompareField("id", fields.Equal("a")))

	t.Run("item", test(
		fields.EvaluateItem{Alias: "i1", ID: "a", TimeAggregation: fields.TimeAggregationAvg, State: 1, EngUnit: "s"},
		`{"alias":"i1","id":"a","timeAggregation":"avg","engUnit":"s"}`,
	))
	t.Run("item with state", test(
		fields.EvaluateItem{Alias: "i1", ID: "a", TimeAggregation: fields.TimeAggregationRate, Lead: 1, Lag: 2},
		`{"alias":"i1","id":"a","timeAggregation":"state-rate","state":0,"lead":1,"lag":2}`,
	))
	t.Run("group", test(
		fields.EvaluateGroup{
			Alias: "g1", Filter: filter, TimeAggregation: fields.TimeAggregationAvg,
			GroupAggregation: fields.GroupAggregationSum, State: 1, EngUnit: "s",
		},
		`{"alias":"g1","filter":{"id":{"$in":["a"]}},"timeAggregation":"avg","groupAggregation":"sum","engUnit":"s"}`,
	))
	t.Run("group with state", test(
		fields.EvaluateGroup{Alias: "g1", Filter: filter, TimeAggregation: fields.TimeAggregationPercent},
		`{"alias":"g1","filter":{"id":{"$in":["a"]}},"timeAggregation":"state-percent","state":0}`,
	))
	t.Run("group without filter", test(
		fields.EvaluateGroup{Alias: "g1"},
		`{"alias":"g1","filter":{}}`,
	))
	t.Run("group with query", test(
		fields.EvaluateGroup{Alias: "g1", Query: fields.Query().Where(filter).Limit(10)},
		`{"alias":"g1","query":{"filter":{"id":{"$in":["a"]}},"limit":10,"skip":0,"total":false}}`,
	))
	t.Run("calculation", test(
		fields.Calculation{Alias: "c1", Formula: "i1"},
		`{"alias":"c1","formula":"i1"}`,
	))
	t.Run("calculation with engUnit", test(
		fields.Calculation{Alias: "c1", Formula: "i1", EngUnit: "s"},
		`{"alias":"c1","formula":"i1","engUnit":"s"}`,
	))
}

func TestResourceQueryIsZero(t *testing.T) {
	test := func(q fields.ResourceQuery, expect bool) func(t *testing.T) {
		return func(t *testing.T) {
			if got := q.IsZero(); got != expect {
				t.Errorf("Unexpected result:\n got: %t\nwant: %t", got, expect)
			}
		}
	}

	t.Run("zero value", test(fields.ResourceQuery{}, true))
	t.Run("empty query", test(fields.Query(), true))
	t.Run("match all", test(fields.Query().Where(fields.FilterAll()), true))
	t.Run("filter", test(fields.Query().Where(fields.CompareField("id", fields.Equal("a"))), false))
	t.Run("sort", test(fields.Query().Sort("id"), false))
	t.Run("limit", test(fields.Query().Limit(10), false))
	t.Run("zero limit", test(fields.Query().Limit(0), false))
	t.Run("skip", test(fields.Query().Skip(1), false))
	t.Run("total", test(fields.Query().Total(true), false))
}
