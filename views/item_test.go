// Copyright 2022-2026 Searis AS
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
	"encoding/json"
	"testing"
	"time"

	"github.com/clarify/clarify-go/views"
)

func TestItemSelectMarshalJSON(t *testing.T) {
	itemID := "123"
	now := time.Now()
	expectSHA1 := "cc65e86b937c9d743a2b004b4f5de9ccde46bfc8"
	item := views.Item{
		Identifier: views.Identifier{
			Type: "items",
			ID:   itemID,
		},
		Meta: views.Meta{
			CreatedAt: now,
			UpdatedAt: now,
		},
		Attributes: views.ItemAttributes{
			ItemSaveAttributes: views.ItemSaveAttributes{
				Name: "test",
			},
		},
	}
	data, err := item.MarshalJSON()
	if err != nil {
		t.Errorf("json.Marshal returns an error: %v", err)
	}
	var check struct {
		Meta views.Meta
	}
	if err := json.Unmarshal(data, &check); err != nil {
		t.Errorf("json.Unmarshal returns an error: %v", err)
	}
	if sha1 := check.Meta.AttributesHash.String(); sha1 != expectSHA1 {
		t.Errorf("Unexpected value for meta.attributesHash:\n got: %q\nwant: %q", sha1, expectSHA1)
	}
	if sha1 := item.Meta.AttributesHash.String(); sha1 != "" {
		t.Errorf("Expectted item.Meta.AttributesHash is unchanged:\n got: %q\nwant: \"\"", sha1)
	}
}

func TestItemRelationshipsDecode(t *testing.T) {
	// The admin select view sends organization and signals. The clarify
	// select view sends organization only.
	const data = `{"organization":{"data":{"type":"organizations","id":"org1"}},` +
		`"signals":{"meta":{"reverse":true,"omitted":true},"data":[]}}`

	var rel views.ItemRelationships
	decodeStrict(t, data, &rel)

	if got, want := rel.Organization.Data.ID, "org1"; got != want {
		t.Errorf("Unexpected organization ID:\n got: %q\nwant: %q", got, want)
	}
	if got, want := rel.Signals.Data, 0; len(got) != want {
		t.Errorf("Unexpected signals length:\n got: %d\nwant: %d", len(got), want)
	}
	if _, ok := rel.Signals.Meta["reverse"]; !ok {
		t.Errorf("Expected signals.meta to hold the reverse key")
	}
}
