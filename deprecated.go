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

package clarify

import (
	"github.com/clarify/clarify-go/fields"
	"github.com/clarify/clarify-go/views"
)

// This file holds the method names from before API v1.2. To replace them in
// your code, run:
//
//	go fix ./...

// SaveSignals returns a new request for updating signal meta-data in Clarify.
//
// Deprecated: Use [IntegrationSignals.Save].
//
//go:fix inline
func (c Client) SaveSignals(inputs map[string]views.SignalSave) SaveSignalRequest {
	return c.Integration().Signals.Save(inputs)
}

// SaveSignals returns a new request for updating signal meta-data in Clarify.
//
// Deprecated: Use [IntegrationSignals.Save].
//
//go:fix inline
func (ns IntegrationNamespace) SaveSignals(inputs map[string]views.SignalSave) SaveSignalRequest {
	return ns.Signals.Save(inputs)
}

// SelectSignals returns a new request for querying signals and related
// resources.
//
// Deprecated: Use [AdminSignals.Select].
//
//go:fix inline
func (ns AdminNamespace) SelectSignals(integration string, q fields.ResourceQuery) SelectSignalsRequest {
	return ns.Signals.Select(integration, q)
}

// PublishSignals returns a new request for publishing signals as items.
//
// Deprecated: Use [AdminSignals.Publish].
//
//go:fix inline
func (ns AdminNamespace) PublishSignals(integration string, itemsBySignal map[string]views.ItemSave) PublishSignalsRequest {
	return ns.Signals.Publish(integration, itemsBySignal)
}

// SelectItems returns a request for querying items.
//
// Deprecated: Use [ClarifyItems.Select].
//
//go:fix inline
func (ns ClarifyNamespace) SelectItems(q fields.ResourceQuery) SelectItemsRequest {
	return ns.Items.Select(q)
}
