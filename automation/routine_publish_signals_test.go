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
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/automation"
	"github.com/clarify/clarify-go/jsonrpc"
)

const (
	methodPublishSignals = "admin.signals.publish"
	methodSelectSignals  = "admin.signals.select"
)

// rpcParams holds the request parameters that the tests inspect.
type rpcParams struct {
	Integration string `json:"integration"`
	Query       struct {
		Skip int `json:"skip"`
	} `json:"query"`
	ItemsBySignal map[string]json.RawMessage `json:"itemsBySignal"`
	Data          struct {
		Filter struct {
			Times map[string]string `json:"times"`
		} `json:"filter"`
		Rollup string `json:"rollup"`
	} `json:"data"`
}

// handlerFunc returns the raw JSON result for a method and its parameters.
type handlerFunc func(method string, params rpcParams) (string, error)

func (f handlerFunc) Do(_ context.Context, req jsonrpc.Request, result any) error {
	data, err := json.Marshal(req.Params)
	if err != nil {
		return err
	}
	var params rpcParams
	if err := json.Unmarshal(data, &params); err != nil {
		return err
	}
	raw, err := f(req.Method, params)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), result)
}

func testConfig(h jsonrpc.Handler) *automation.Config {
	return automation.NewConfig(clarify.NewClient("c1", h)).
		WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// publishedSignals runs the routine for all listed integrations, and returns
// the published signals as "<integration>/<signal>". The signals parameter
// holds the number of signals per integration.
func publishedSignals(t *testing.T, integrations []string, signals map[string]int) []string {
	t.Helper()

	const pageSize = 1000

	var published []string
	h := handlerFunc(func(method string, params rpcParams) (string, error) {
		switch method {
		case methodSelectSignals:
			total := signals[params.Integration]
			page := []map[string]string{}
			for i := params.Query.Skip; i < min(total, params.Query.Skip+pageSize); i++ {
				page = append(page, map[string]string{"type": "signals", "id": fmt.Sprintf("s%d", i)})
			}
			data, err := json.Marshal(page)
			return fmt.Sprintf(`{"meta":{"total":%d},"data":%s}`, total, data), err
		case methodPublishSignals:
			// API v1.2 rejects an empty itemsBySignal map.
			if len(params.ItemsBySignal) == 0 {
				return "", fmt.Errorf("itemsBySignal: length must be greater than 0")
			}
			for id := range params.ItemsBySignal {
				published = append(published, params.Integration+"/"+id)
			}
			return `{"itemsBySignal":{}}`, nil
		}
		return "", fmt.Errorf("unexpected method %q", method)
	})

	routine := automation.PublishSignals{Integrations: integrations}
	if err := routine.Do(context.Background(), testConfig(h).WithEarlyOut(true)); err != nil {
		t.Fatalf("Do returns an error: %v", err)
	}
	slices.Sort(published)
	return published
}

func TestPublishSignalsWithoutItems(t *testing.T) {
	if got := publishedSignals(t, []string{"a"}, nil); len(got) != 0 {
		t.Errorf("Unexpected published signals:\n got: %v\nwant: none", got)
	}
}

func TestPublishSignalsMixedIntegrations(t *testing.T) {
	got := publishedSignals(t, []string{"a", "b", "c"}, map[string]int{"a": 1, "c": 1})
	want := []string{"a/s0", "c/s0"}
	if !slices.Equal(got, want) {
		t.Errorf("Unexpected published signals:\n got: %v\nwant: %v", got, want)
	}
}

func TestPublishSignalsMultiplePages(t *testing.T) {
	got := publishedSignals(t, []string{"a", "b"}, map[string]int{"a": 1001, "b": 1001})
	if want := 2002; len(got) != want {
		t.Errorf("Unexpected number of published signals:\n got: %d\nwant: %d", len(got), want)
	}
}
