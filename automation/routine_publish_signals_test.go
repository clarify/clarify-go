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

const methodPublishSignals = "admin.publishSignals"

// recordingHandler records the RPC methods that the client calls, and answers
// with canned results.
type recordingHandler struct {
	methods []string
	results map[string]string
}

func (h *recordingHandler) Do(_ context.Context, req jsonrpc.Request, result any) error {
	h.methods = append(h.methods, req.Method)

	raw, ok := h.results[req.Method]
	if !ok {
		return fmt.Errorf("no canned result for method %q", req.Method)
	}
	return json.Unmarshal([]byte(raw), result)
}

func TestPublishSignalsWithoutItems(t *testing.T) {
	const integrationID = "c1"
	const emptySelection = `{"meta":{"total":0,"format":{"dataAsArray":true,` +
		`"groupIncludedByType":true}},"data":[],"included":{"items":[]}}`

	h := &recordingHandler{
		results: map[string]string{
			"admin.selectSignals": emptySelection,
		},
	}
	cfg := automation.NewConfig(clarify.NewClient(integrationID, h)).
		WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))

	routine := automation.PublishSignals{Integrations: []string{integrationID}}
	if err := routine.Do(context.Background(), cfg); err != nil {
		t.Fatalf("Do returns an error: %v", err)
	}

	// API v1.2 rejects an empty itemsBySignal map, so the routine must not
	// call the method when the selection is empty.
	if slices.Contains(h.methods, methodPublishSignals) {
		t.Errorf("Unexpected call to %s when there are no items", methodPublishSignals)
	}
}
