// Copyright 2024 Searis AS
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

package test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"testing"
	"time"

	clarify "github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/fields"
)

func TestEvaluate(t *testing.T) {
	ctx := context.Background()
	creds := credentialsFromEnv(t)
	client := creds.Client(ctx)
	prefix := prefixFromTestName()
	a := TestArgs{
		ctx:         ctx,
		integration: creds.Integration,
		client:      client,
		prefix:      prefix,
	}

	mustApplyTestArgs(a, onlyError(insertDefault), onlyError(saveSignalsDefault), onlyError(publishSignalsDefault))

	t0, t1 := timeRange()
	ir, err := selectItemsDefault(a)
	if err != nil {
		t.Errorf("%v", err)
	}

	itemIDs := getListFromResponse(ir)

	type testCase struct {
		testArgs         TestArgs
		itemIDs          []string
		filter           fields.ResourceFilter
		data             fields.DataQuery
		timeAggregation  fields.TimeAggregation
		groupAggregation fields.GroupAggregation
		expectedFields   func(*clarify.EvaluateResult) bool
	}

	test := func(tc testCase) func(t *testing.T) {
		return func(t *testing.T) {
			t.Helper()

			result, err := evaluate(tc.testArgs.ctx, tc.testArgs.client, tc.itemIDs, tc.filter, tc.data, tc.timeAggregation, tc.groupAggregation)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			} else if !tc.expectedFields(result) {
				t.Errorf("unexpected field found!")
			}

			mustPrintJSON(t, result)
		}
	}

	ef := func(er *clarify.EvaluateResult) bool {
		// this could be done better!
		// like some kind of order of items, groups, and calculations as test input,
		// looped through here to verify they exist in the output.
		keys := []string{"i0", "i1", "c1", "c2", "c3", "g1"}
		ok := true
		for _, key := range keys {
			_, kok := er.Data[key]
			ok = ok && kok
		}

		return ok
	}

	t.Run("basic evaluate test", test(testCase{
		testArgs:         a,
		itemIDs:          itemIDs,
		filter:           annotationFilter(a.prefix),
		data:             fields.Data().Where(fields.TimeRange(t0, t1)).RollupDuration(time.Hour, time.Monday),
		timeAggregation:  fields.TimeAggregationAvg,
		groupAggregation: fields.GroupAggregationAvg,
		expectedFields:   ef,
	}))

	taggs := []fields.TimeAggregation{
		fields.TimeAggregationCount,
		fields.TimeAggregationMin,
		fields.TimeAggregationMax,
		fields.TimeAggregationSum,
		fields.TimeAggregationAvg,
		fields.TimeAggregationSeconds,
		fields.TimeAggregationPercent,
		fields.TimeAggregationRate,
	}
	for _, tagg := range taggs {
		t.Run("time aggregation test type "+fmt.Sprint(tagg), test(testCase{
			testArgs:         a,
			itemIDs:          itemIDs,
			filter:           annotationFilter(a.prefix),
			data:             fields.Data().Where(fields.TimeRange(t0, t1)).RollupDuration(time.Hour, time.Monday),
			timeAggregation:  tagg,
			groupAggregation: fields.GroupAggregationAvg,
			expectedFields:   ef,
		}))
	}

	gaggs := []fields.GroupAggregation{
		fields.GroupAggregationCount,
		fields.GroupAggregationMin,
		fields.GroupAggregationMax,
		fields.GroupAggregationSum,
		fields.GroupAggregationAvg,
	}
	for _, gagg := range gaggs {
		t.Run("group aggregation test type "+fmt.Sprint(gagg), test(testCase{
			testArgs:         a,
			itemIDs:          itemIDs,
			filter:           annotationFilter(a.prefix),
			data:             fields.Data().Where(fields.TimeRange(t0, t1)).RollupDuration(time.Hour, time.Monday),
			timeAggregation:  fields.TimeAggregationAvg,
			groupAggregation: gagg,
			expectedFields:   ef,
		}))
	}

	data := fields.Data().Where(fields.TimeRange(t0, t1)).RollupDuration(time.Hour, time.Monday)
	t.Run("group members", testGroupMembers(a, itemIDs, data))
	t.Run("engUnit", testEngUnit(a, itemIDs, data))
}

// testGroupMembers verifies that a group holds the data for only the items that
// match its filter.
func testGroupMembers(a TestArgs, itemIDs []string, data fields.DataQuery) func(t *testing.T) {
	return func(t *testing.T) {
		if len(itemIDs) < 2 {
			t.Fatalf("Expected at least 2 items, got: %d", len(itemIDs))
		}
		items := []fields.EvaluateItem{
			{Alias: "i0", ID: itemIDs[0], TimeAggregation: fields.TimeAggregationAvg},
			{Alias: "i1", ID: itemIDs[1], TimeAggregation: fields.TimeAggregationAvg},
		}
		group := fields.EvaluateGroup{
			TimeAggregation:  fields.TimeAggregationAvg,
			GroupAggregation: fields.GroupAggregationSum,
		}
		one, both := group, group
		one.Alias, one.Filter = "one", idFilter(itemIDs[0])
		both.Alias, both.Filter = "both", idFilter(itemIDs[0], itemIDs[1])

		result, err := a.client.Clarify().Evaluate(data).
			Items(items...).
			Groups(one, both).
			Calculations(fields.Calculation{Alias: "c1", Formula: "i0 + i1"}).
			Do(a.ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		expectEqualSeries(t, result, "one", "i0")
		expectEqualSeries(t, result, "both", "c1")

		// Verify that existing code with a group query gets the same result.
		one = group
		one.Alias, one.Query = "one", fields.Query().Where(idFilter(itemIDs[0])).Limit(1)
		result, err = a.client.Clarify().Evaluate(data).
			Items(items...).
			Groups(one).
			Do(a.ctx)
		if err != nil {
			t.Fatalf("Unexpected error for a group with a query: %v", err)
		}
		expectEqualSeries(t, result, "one", "i0")
	}
}

// testEngUnit verifies that the engUnit is used, with formulas that need a
// time unit.
func testEngUnit(a TestArgs, itemIDs []string, data fields.DataQuery) func(t *testing.T) {
	request := func(engUnit string) map[string]clarify.EvaluateRequest {
		req := a.client.Clarify().Evaluate(data)
		item := fields.EvaluateItem{Alias: "i0", ID: itemIDs[0], TimeAggregation: fields.TimeAggregationAvg}
		itemWithUnit := item
		itemWithUnit.EngUnit = engUnit

		return map[string]clarify.EvaluateRequest{
			"item": req.
				Items(itemWithUnit).
				Calculations(fields.Calculation{Alias: "c1", Formula: "segfill(i0)"}),
			"group": req.
				Groups(fields.EvaluateGroup{
					Alias:            "g0",
					Filter:           idFilter(itemIDs[0]),
					TimeAggregation:  fields.TimeAggregationAvg,
					GroupAggregation: fields.GroupAggregationAvg,
					EngUnit:          engUnit,
				}).
				Calculations(fields.Calculation{Alias: "c1", Formula: "segfill(g0)"}),
			"calculation": req.
				Items(item).
				Calculations(
					fields.Calculation{Alias: "c0", Formula: "3600", EngUnit: engUnit},
					fields.Calculation{Alias: "c1", Formula: "rollup_count(i0, c0)"},
				),
		}
	}

	return func(t *testing.T) {
		for name, req := range request("") {
			if _, err := req.Do(a.ctx); !errors.Is(err, clarify.ErrPartialResult) {
				t.Errorf("%s without engUnit: unexpected error:\n got: %v\nwant: %v", name, err, clarify.ErrPartialResult)
			}
		}
		for name, req := range request("s") {
			if _, err := req.Do(a.ctx); err != nil {
				t.Errorf("%s with engUnit: unexpected error: %v", name, err)
			}
		}
	}
}

// idFilter builds a filter for resources with one of the given IDs.
func idFilter(ids ...string) fields.ResourceFilter {
	return fields.Or(Map(func(id string) fields.ResourceFilterType {
		return fields.CompareField("id", fields.Equal(id))
	}, ids)...)
}

// expectEqualSeries verifies that two series in the result have the same data.
func expectEqualSeries(t *testing.T, result *clarify.EvaluateResult, gotKey, wantKey string) {
	t.Helper()

	got, want := result.Data[gotKey], result.Data[wantKey]
	equal := len(want) > 0 && maps.EqualFunc(got, want, func(a, b float64) bool {
		return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b))
	})
	if !equal {
		t.Errorf("Unexpected data for %s, expected the same as for %s:\n got: %v\nwant: %v", gotKey, wantKey, got, want)
	}
}

func evaluate(ctx context.Context, client *clarify.Client, itemIDs []string, filter fields.ResourceFilter, data fields.DataQuery, timeAggregation fields.TimeAggregation, groupAggregation fields.GroupAggregation) (*clarify.EvaluateResult, error) {
	f := func(i int, itemID string) fields.EvaluateItem {
		return fields.EvaluateItem{
			Alias:           fmt.Sprintf("i%d", i),
			ID:              itemID,
			TimeAggregation: timeAggregation,
			State:           10,
		}
	}
	items := MapIndex(f, itemIDs)
	groups := []fields.EvaluateGroup{
		{
			Alias:            "g1",
			Filter:           filter,
			TimeAggregation:  timeAggregation,
			GroupAggregation: groupAggregation,
			State:            10,
		},
	}
	calculations := []fields.Calculation{
		{Alias: "c1", Formula: "sin(g1)"},
		{Alias: "c2", Formula: "sin(2*PI*time_seconds/3600)"},
		{Alias: "c3", Formula: "max(c1,c2)"},
	}
	result, err := client.Clarify().Evaluate(data).
		Items(items...).
		Groups(groups...).
		Calculations(calculations...).
		Include("items").
		Do(ctx)

	return result, err
}

func getListFromResponse(sir *clarify.SelectItemsResult) []string {
	itemIDs := make([]string, 0, len(sir.Data))
	for _, d := range sir.Data {
		itemIDs = append(itemIDs, d.ID)
	}

	return itemIDs
}
