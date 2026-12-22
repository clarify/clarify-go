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

package automation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/automation"
	"github.com/clarify/clarify-go/fields"
)

const emptyDataFrame = `{"meta":{"total":1},"data":{"times":[],"series":{}}}`

func TestEvaluateActionsDataQuery(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 := t0.AddDate(0, 2, 0)
	timeFunc := func(time.Time) (gte, lt time.Time) { return t0, t1 }

	type testCase struct {
		bucket       fields.CalendarDuration
		expectRollup string
	}

	test := func(tc testCase) func(t *testing.T) {
		return func(t *testing.T) {
			var got rpcParams
			h := handlerFunc(func(_ string, params rpcParams) (string, error) {
				got = params
				return emptyDataFrame, nil
			})
			routine := automation.EvaluateActions{TimeFunc: timeFunc, RollupBucket: tc.bucket}
			if err := routine.Do(context.Background(), testConfig(h)); err != nil {
				t.Fatalf("Do returns an error: %v", err)
			}
			if got.Data.Rollup != tc.expectRollup {
				t.Errorf("Unexpected rollup:\n got: %q\nwant: %q", got.Data.Rollup, tc.expectRollup)
			}
			gte, lt := got.Data.Filter.Times["$gte"], got.Data.Filter.Times["$lt"]
			if gte != t0.Format(time.RFC3339) || lt != t1.Format(time.RFC3339) {
				t.Errorf("Unexpected time range:\n got: %s to %s\nwant: %s to %s", gte, lt, t0, t1)
			}
		}
	}

	t.Run("window", test(testCase{expectRollup: "window"}))
	t.Run("duration", test(testCase{bucket: fields.FixedCalendarDuration(time.Hour), expectRollup: "PT1H"}))
	t.Run("months", test(testCase{bucket: fields.MonthDuration(1), expectRollup: "P1M"}))
}

func TestEvaluateActionsDefaultTimeRange(t *testing.T) {
	var got rpcParams
	h := handlerFunc(func(_ string, params rpcParams) (string, error) {
		got = params
		return emptyDataFrame, nil
	})
	before := time.Now()
	if err := (automation.EvaluateActions{}).Do(context.Background(), testConfig(h)); err != nil {
		t.Fatalf("Do returns an error: %v", err)
	}

	gte, err := time.Parse(time.RFC3339, got.Data.Filter.Times["$gte"])
	if err != nil {
		t.Fatalf("Unexpected $gte: %v", err)
	}
	lt, err := time.Parse(time.RFC3339, got.Data.Filter.Times["$lt"])
	if err != nil {
		t.Fatalf("Unexpected $lt: %v", err)
	}
	if d := lt.Sub(gte); d != time.Hour {
		t.Errorf("Unexpected window size:\n got: %s\nwant: %s", d, time.Hour)
	}
	if lt.Before(before.Truncate(time.Second)) {
		t.Errorf("Unexpected end of window:\n got: %s\nwant: %s or later", lt, before)
	}
}

func TestEvaluateActionsStopsOnIssues(t *testing.T) {
	h := handlerFunc(func(string, rpcParams) (string, error) {
		return `{"meta":{"total":1,"issues":{"calculations.0":["unknown parameter a"]}},` +
			`"data":{"times":[],"series":{}}}`, nil
	})
	var actionRun bool
	routine := automation.EvaluateActions{
		Actions: []automation.ActionFunc{
			func(context.Context, *automation.Config, *automation.EvaluateResult) bool {
				actionRun = true
				return true
			},
		},
	}
	err := routine.Do(context.Background(), testConfig(h))
	if !errors.Is(err, clarify.ErrPartialResult) {
		t.Errorf("Unexpected error:\n got: %v\nwant: %v", err, clarify.ErrPartialResult)
	}
	if actionRun {
		t.Errorf("Unexpected action run on a partial result")
	}
}
