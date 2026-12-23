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

package clarifyx_test

import (
	"context"
	"testing"

	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/fields"
	"github.com/clarify/clarify-go/jsonrpc"
	clarifyx "github.com/clarify/clarify-go/x"
)

// recordHandler records the last request, and returns an empty result.
type recordHandler struct {
	req jsonrpc.Request
}

func (h *recordHandler) Do(ctx context.Context, req jsonrpc.Request, result any) error {
	h.req = req
	return nil
}

func TestMovedMethods(t *testing.T) {
	type testCase struct {
		do     func(ns clarifyx.AdminNamespace) error
		method string
		item   any
	}

	test := func(tc testCase) func(t *testing.T) {
		return func(t *testing.T) {
			var h recordHandler
			if err := tc.do(clarifyx.Upgrade(clarify.NewClient("c1", &h)).Admin()); err != nil {
				t.Fatalf("Do returns an error: %v", err)
			}
			if h.req.Method != tc.method {
				t.Errorf("Unexpected method:\n got: %s\nwant: %s", h.req.Method, tc.method)
			}
			if got, want := h.req.APIVersion, "1.2"; got != want {
				t.Errorf("Unexpected API version:\n got: %s\nwant: %s", got, want)
			}
			params, _ := h.req.Params.(map[string]any)
			if got, want := params["integration"], "c2"; got != want {
				t.Errorf("Unexpected integration:\n got: %v\nwant: %v", got, want)
			}
			if got := params["item"]; got != tc.item {
				t.Errorf("Unexpected item:\n got: %v\nwant: %v", got, tc.item)
			}
		}
	}

	t.Run("connect", test(testCase{
		do: func(ns clarifyx.AdminNamespace) error {
			_, err := ns.ConnectSignals("c2", "i1", fields.Query()).Do(context.Background())
			return err
		},
		method: "admin.signals.connect",
		item:   "i1",
	}))
	t.Run("disconnect", test(testCase{
		do: func(ns clarifyx.AdminNamespace) error {
			_, err := ns.DisconnectSignals("c2", fields.Query()).Do(context.Background())
			return err
		},
		method: "admin.signals.disconnect",
	}))
}
