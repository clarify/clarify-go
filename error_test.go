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
	"testing"

	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/fields"
)

func TestPartialResultErrorCompare(t *testing.T) {
	client := clarify.NewClient("c1", mockRPCHandler{"clarify.evaluate": {
		rawResult: json.RawMessage(`{"meta":{"total":1,"issues":{"items.0":["not found"]}},"data":{"times":[],"series":{}}}`),
	}})
	_, err1 := client.Clarify().Evaluate(fields.Data()).Do(context.Background())
	_, err2 := client.Clarify().Evaluate(fields.Data()).Do(context.Background())

	// The error holds a map. To compare two of them must not panic.
	if errors.Is(err1, err2) {
		t.Errorf("Expected errors from two requests to be different")
	}
	if !errors.Is(err1, err1) {
		t.Errorf("Expected the error to match itself")
	}
}
