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

package views_test

import (
	"testing"

	"github.com/clarify/clarify-go/views"
)

// Resources as formatted by API v1.2.
const (
	organizationJSON = `{"type":"organizations","id":"o1","meta":{"attributesHash":"00","relationshipsHash":"00"},` +
		`"attributes":{"name":"Org"},"relationships":{}}`
	integrationJSON = `{"type":"integrations","id":"int1","meta":{"attributesHash":"00","relationshipsHash":"00"},` +
		`"attributes":{"name":"Int","description":"Desc"},"relationships":{` +
		`"organization":{"data":{"type":"organizations","id":"o1"}},` +
		`"signals":{"meta":{"reverse":true,"omitted":false},"data":[{"type":"signals","id":"s1"}]}}}`
	signalJSON = `{"type":"signals","id":"s1","meta":{},"attributes":{"name":"Sig","input":"a"},"relationships":{` +
		`"integration":{"data":{"type":"integrations","id":"int1"}},"item":{"data":null}}}`
)

func TestIntegrationDecode(t *testing.T) {
	var got views.Integration
	decodeStrict(t, integrationJSON, &got)

	if got.ID != "int1" || got.Attributes.Name != "Int" || got.Attributes.Description != "Desc" {
		t.Errorf("Unexpected integration: %+v", got)
	}
	if got.Relationships.Organization.Data.ID != "o1" {
		t.Errorf("Unexpected organization: %+v", got.Relationships.Organization)
	}
	if rel := got.Relationships.Signals; len(rel.Data) != 1 || rel.Data[0].ID != "s1" {
		t.Errorf("Unexpected signals: %+v", rel)
	}
}

func TestIncludeDecode(t *testing.T) {
	t.Run("signal", func(t *testing.T) {
		var got views.SignalInclude
		decodeStrict(t, `{"integrations":[`+integrationJSON+`]}`, &got)
		if len(got.Integrations) != 1 || got.Integrations[0].ID != "int1" {
			t.Errorf("Unexpected integrations: %+v", got.Integrations)
		}
	})
	t.Run("item", func(t *testing.T) {
		var got views.ItemInclude
		decodeStrict(t, `{"organizations":[`+organizationJSON+`],"signals":[`+signalJSON+`]}`, &got)
		if len(got.Organizations) != 1 || got.Organizations[0].Attributes.Name != "Org" {
			t.Errorf("Unexpected organizations: %+v", got.Organizations)
		}
		if len(got.Signals) != 1 || got.Signals[0].ID != "s1" {
			t.Errorf("Unexpected signals: %+v", got.Signals)
		}
	})
	t.Run("integration", func(t *testing.T) {
		var got views.IntegrationInclude
		decodeStrict(t, `{"organizations":[`+organizationJSON+`],"signals":[`+signalJSON+`]}`, &got)
		if len(got.Organizations) != 1 || got.Organizations[0].ID != "o1" {
			t.Errorf("Unexpected organizations: %+v", got.Organizations)
		}
		if len(got.Signals) != 1 || got.Signals[0].ID != "s1" {
			t.Errorf("Unexpected signals: %+v", got.Signals)
		}
	})
}
