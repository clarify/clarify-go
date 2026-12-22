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

// Package clarifyx gives access to experimental methods. There are currently no
// experimental methods. ConnectSignals and DisconnectSignals have moved to the
// clarify package.
package clarifyx

import (
	"github.com/clarify/clarify-go"

	"github.com/clarify/clarify-go/fields"
)

// Client extends the clarify client with experimental methods.
type Client struct {
	clarify.Client
}

// Upgrade returns a client with access to experimental methods.
func Upgrade(c *clarify.Client) Client {
	return Client{Client: *c}
}

// Admin return a handler for initializing methods that require access to the
// admin namespace.
func (c Client) Admin() AdminNamespace {
	return AdminNamespace{AdminNamespace: c.Client.Admin()}
}

// AdminNamespace extends the clarify admin namespace with experimental methods.
type AdminNamespace struct {
	clarify.AdminNamespace
}

// ConnectSignals returns a new request for connecting signals to an item.
//
// Deprecated: Use [clarify.AdminSignals.Connect].
//
//go:fix inline
func (ns AdminNamespace) ConnectSignals(integration, item string, q fields.ResourceQuery) clarify.ConnectSignalsRequest {
	return ns.Signals.Connect(integration, item, q)
}

// ConnectSignalsRequest describe an initialized admin.signals.connect RPC
// request with access to a request handler.
//
// Deprecated: Use [clarify.ConnectSignalsRequest].
//
//go:fix inline
type ConnectSignalsRequest = clarify.ConnectSignalsRequest

// ConnectSignalsResult describe the result format for a ConnectSignalsRequest.
//
// Deprecated: Use [clarify.ConnectSignalsResult].
//
//go:fix inline
type ConnectSignalsResult = clarify.ConnectSignalsResult

// DisconnectSignals returns a new request for disconnecting signals from their
// items.
//
// Deprecated: Use [clarify.AdminSignals.Disconnect].
//
//go:fix inline
func (ns AdminNamespace) DisconnectSignals(integration string, q fields.ResourceQuery) clarify.DisconnectSignalsRequest {
	return ns.Signals.Disconnect(integration, q)
}

// DisconnectSignalsRequest describe an initialized admin.signals.disconnect RPC
// request with access to a request handler.
//
// Deprecated: Use [clarify.DisconnectSignalsRequest].
//
//go:fix inline
type DisconnectSignalsRequest = clarify.DisconnectSignalsRequest

// DisconnectSignalsResult describe the result format for a
// DisconnectSignalsRequest.
//
// Deprecated: Use [clarify.DisconnectSignalsResult].
//
//go:fix inline
type DisconnectSignalsResult = clarify.DisconnectSignalsResult
