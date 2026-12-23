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

package clarify

import (
	"context"
	"fmt"
	"slices"

	"github.com/clarify/clarify-go/fields"
	"github.com/clarify/clarify-go/internal/request"
	"github.com/clarify/clarify-go/jsonrpc"
	"github.com/clarify/clarify-go/views"
)

const (
	apiVersion = "1.2"

	// apiVersionGroupQuery is the last API version where evaluate groups have a
	// query and not a filter.
	apiVersionGroupQuery = "1.2alpha1"

	paramCalculations   jsonrpc.ParamName = "calculations"
	paramCreateOnly     jsonrpc.ParamName = "createOnly"
	paramData           jsonrpc.ParamName = "data"
	paramDryRun         jsonrpc.ParamName = "dryRun"
	paramFormat         jsonrpc.ParamName = "format"
	paramIntegration    jsonrpc.ParamName = "integration"
	paramItem           jsonrpc.ParamName = "item"
	paramItems          jsonrpc.ParamName = "items"
	paramGroups         jsonrpc.ParamName = "groups"
	paramItemsBySignal  jsonrpc.ParamName = "itemsBySignal"
	paramQuery          jsonrpc.ParamName = "query"
	paramSignalsByInput jsonrpc.ParamName = "signalsByInput"
)

// paramSelectFormat is the only format that the select results can decode.
var paramSelectFormat = paramFormat.Value(views.SelectionFormat{
	DataAsArray:         true,
	GroupIncludedByType: true,
})

// Client allows calling JSON RPC methods against Clarify.
type Client struct {
	ns IntegrationNamespace
}

// NewClient can be used to initialize an integration client from a
// jsonrpc.Handler implementation.
func NewClient(integration string, h jsonrpc.Handler) *Client {
	return &Client{ns: IntegrationNamespace{
		Signals: IntegrationSignals{integration: integration, h: h},

		integration: integration,
		h:           h,
	}}
}

// Insert returns a new request for inserting data to clarify. When referencing
// input IDs that don't exist for the current integration, new signals are
// created automatically on demand.
//
// c.Insert(data) is a short-hand for c.Integration().Insert(data).
func (c Client) Insert(data views.DataFrame) InsertRequest {
	return c.ns.Insert(data)
}

// Integration return a handler for initializing methods that require access to
// the integration namespace.
//
// All integrations got access to the integration namespace.
func (c Client) Integration() IntegrationNamespace {
	return c.ns
}

// Admin return a handler for initializing methods that require access to the
// admin namespace.
//
// Access to the admin namespace must be explicitly granted per integration in
// the Clarify admin panel. Do not grant excessive permissions.
func (c Client) Admin() AdminNamespace {
	return AdminNamespace{
		Integrations: AdminIntegrations{h: c.ns.h},
		Items:        AdminItems{h: c.ns.h},
		Signals:      AdminSignals{h: c.ns.h},

		h: c.ns.h,
	}
}

// Clarify return a handler for initializing methods that require access to
// the clarify namespace.
//
// Access to the clarify namespace must be explicitly granted per integration in
// the Clarify admin panel.  Do not grant excessive permissions.
func (c Client) Clarify() ClarifyNamespace {
	return ClarifyNamespace{
		Items: ClarifyItems{h: c.ns.h},

		h: c.ns.h,
	}
}

// IntegrationNamespace gives access to the methods in the integration
// namespace.
type IntegrationNamespace struct {
	// Signals gives access to the integration.signals methods.
	Signals IntegrationSignals

	integration string
	h           jsonrpc.Handler
}

// Insert returns a new request for inserting data to clarify. When referencing
// input IDs that don't exist for the current integration, new signals are
// created automatically on demand.
func (ns IntegrationNamespace) Insert(data views.DataFrame) InsertRequest {
	return InsertRequest{
		parent: methodInsert.NewRequest(ns.h, paramIntegration.Value(ns.integration), paramData.Value(data)),
	}
}

// InsertRequest describe an initialized integration.insert RPC request with
// access to a request handler.
type InsertRequest struct {
	parent request.Request[InsertResult]
}

// Do performs the request against the server and returns the result.
func (req InsertRequest) Do(ctx context.Context) (*InsertResult, error) {
	return req.parent.Do(ctx)
}

// InsertResult holds the result of an Insert operation.
type InsertResult struct {
	SignalsByInput map[string]views.CreateSummary `json:"signalsByInput"`
}

var methodInsert = request.Method[InsertResult]{
	APIVersion: apiVersion,
	Method:     "integration.insert",
}

// IntegrationSignals gives access to the integration.signals methods.
type IntegrationSignals struct {
	integration string
	h           jsonrpc.Handler
}

// Save returns a new request for updating signal meta-data in Clarify. When
// referencing input IDs that don't exist for the current integration, new
// signals are created automatically on demand.
//
// The server returns an error if inputs is empty.
func (r IntegrationSignals) Save(inputs map[string]views.SignalSave) SaveSignalRequest {
	return SaveSignalRequest{
		parent: methodSaveSignals.NewRequest(r.h,
			paramIntegration.Value(r.integration),
			paramSignalsByInput.Value(inputs),
		),
	}
}

// SaveSignalRequest describe an initialized integration.signals.save RPC
// request with access to a request handler.
type SaveSignalRequest struct {
	parent request.Request[SaveSignalsResult]
}

// CreateOnly returns a request that leaves existing signals unchanged when
// enabled.
func (req SaveSignalRequest) CreateOnly(enabled bool) SaveSignalRequest {
	req.parent = req.parent.With(paramCreateOnly.Value(enabled))
	return req
}

// DryRun returns a request that reports the result without saving any changes
// when enabled.
func (req SaveSignalRequest) DryRun(enabled bool) SaveSignalRequest {
	req.parent = req.parent.With(paramDryRun.Value(enabled))
	return req
}

// Do performs the request against the server and returns the result.
func (req SaveSignalRequest) Do(ctx context.Context) (*SaveSignalsResult, error) {
	return req.parent.Do(ctx)
}

// SaveSignalsResult describe the result format for a SaveSignalRequest.
type SaveSignalsResult struct {
	SignalsByInput map[string]views.SaveSummary `json:"signalsByInput"`
}

var methodSaveSignals = request.Method[SaveSignalsResult]{
	APIVersion: apiVersion,
	Method:     "integration.signals.save",
}

// AdminNamespace gives access to the methods in the admin namespace.
type AdminNamespace struct {
	// Integrations gives access to the admin.integrations methods.
	Integrations AdminIntegrations

	// Items gives access to the admin.items methods.
	Items AdminItems

	// Signals gives access to the admin.signals methods.
	Signals AdminSignals

	h jsonrpc.Handler
}

// Handler returns the request handler for the namespace.
func (ns AdminNamespace) Handler() jsonrpc.Handler {
	return ns.h
}

// AdminSignals gives access to the admin.signals methods.
type AdminSignals struct {
	h jsonrpc.Handler
}

// Select returns a new request for querying signals and related resources. The
// relationships that can be included are "item" and "integration".
func (r AdminSignals) Select(integration string, q fields.ResourceQuery) SelectSignalsRequest {
	return SelectSignalsRequest{
		parent: methodSelectSignals.NewRequest(r.h,
			paramIntegration.Value(integration),
			paramQuery.Value(q),
			paramSelectFormat,
		),
	}
}

// SelectSignalsRequest describe an initialized admin.signals.select RPC request
// with access to a request handler.
type SelectSignalsRequest struct {
	parent request.Relational[SelectSignalsResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req SelectSignalsRequest) Include(relationships ...string) SelectSignalsRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// Do performs the request against the server and returns the result.
func (req SelectSignalsRequest) Do(ctx context.Context) (*SelectSignalsResult, error) {
	return req.parent.Do(ctx)
}

// SelectSignalsResult describe the result format for a SelectSignalsRequest.
type SelectSignalsResult = views.Selection[[]views.Signal, views.SignalInclude]

var methodSelectSignals = request.RelationalMethod[SelectSignalsResult]{
	APIVersion: apiVersion,
	Method:     "admin.signals.select",
}

// Publish returns a new request for publishing signals as items.
//
// The server returns an error if itemsBySignal is empty.
func (r AdminSignals) Publish(integration string, itemsBySignal map[string]views.ItemSave) PublishSignalsRequest {
	return PublishSignalsRequest{
		parent: methodPublishSignals.NewRequest(r.h,
			paramIntegration.Value(integration),
			paramItemsBySignal.Value(itemsBySignal),
		),
	}
}

// PublishSignalsRequest describe an initialized admin.signals.publish RPC
// request with access to a request handler.
type PublishSignalsRequest struct {
	parent request.Request[PublishSignalsResult]
}

// CreateOnly returns a request that leaves signals that are already published
// unchanged when enabled.
func (req PublishSignalsRequest) CreateOnly(enabled bool) PublishSignalsRequest {
	req.parent = req.parent.With(paramCreateOnly.Value(enabled))
	return req
}

// DryRun returns a request that reports the result without saving any changes
// when enabled.
func (req PublishSignalsRequest) DryRun(enabled bool) PublishSignalsRequest {
	req.parent = req.parent.With(paramDryRun.Value(enabled))
	return req
}

// Do performs the request against the server and returns the result.
func (req PublishSignalsRequest) Do(ctx context.Context) (*PublishSignalsResult, error) {
	return req.parent.Do(ctx)
}

// PublishSignalsResult describe the result format for a PublishSignalsRequest.
type PublishSignalsResult struct {
	ItemsBySignals map[string]views.SaveSummary `json:"itemsBySignal"`
}

var methodPublishSignals = request.Method[PublishSignalsResult]{
	APIVersion: apiVersion,
	Method:     "admin.signals.publish",
}

// Connect returns a new request for connecting signals that match the query to
// an existing item from the same integration. The result holds the connected
// signals.
//
// The query limit applies. A query without a filter matches any signal in the
// integration. The server returns an error if one of the signals is connected
// to a different item.
func (r AdminSignals) Connect(integration, item string, q fields.ResourceQuery) ConnectSignalsRequest {
	return ConnectSignalsRequest{
		parent: methodConnectSignals.NewRequest(r.h,
			paramIntegration.Value(integration),
			paramItem.Value(item),
			paramQuery.Value(q),
			paramSelectFormat,
		),
	}
}

// ConnectSignalsRequest describe an initialized admin.signals.connect RPC
// request with access to a request handler.
type ConnectSignalsRequest struct {
	parent request.Relational[ConnectSignalsResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req ConnectSignalsRequest) Include(relationships ...string) ConnectSignalsRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// DryRun returns a request that reports the result without saving any changes
// when enabled.
func (req ConnectSignalsRequest) DryRun(enabled bool) ConnectSignalsRequest {
	req.parent = req.parent.With(paramDryRun.Value(enabled))
	return req
}

// Do performs the request against the server and returns the result.
func (req ConnectSignalsRequest) Do(ctx context.Context) (*ConnectSignalsResult, error) {
	return req.parent.Do(ctx)
}

// ConnectSignalsResult describe the result format for a ConnectSignalsRequest.
type ConnectSignalsResult = views.Selection[[]views.Signal, views.SignalInclude]

var methodConnectSignals = request.RelationalMethod[ConnectSignalsResult]{
	APIVersion: apiVersion,
	Method:     "admin.signals.connect",
}

// Disconnect returns a new request for disconnecting signals that match the
// query from their items. The result holds the disconnected signals.
//
// The query limit applies. A query without a filter matches any signal in the
// integration.
func (r AdminSignals) Disconnect(integration string, q fields.ResourceQuery) DisconnectSignalsRequest {
	return DisconnectSignalsRequest{
		parent: methodDisconnectSignals.NewRequest(r.h,
			paramIntegration.Value(integration),
			paramQuery.Value(q),
			paramSelectFormat,
		),
	}
}

// DisconnectSignalsRequest describe an initialized admin.signals.disconnect RPC
// request with access to a request handler.
type DisconnectSignalsRequest struct {
	parent request.Relational[DisconnectSignalsResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req DisconnectSignalsRequest) Include(relationships ...string) DisconnectSignalsRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// DryRun returns a request that reports the result without saving any changes
// when enabled.
func (req DisconnectSignalsRequest) DryRun(enabled bool) DisconnectSignalsRequest {
	req.parent = req.parent.With(paramDryRun.Value(enabled))
	return req
}

// Do performs the request against the server and returns the result.
func (req DisconnectSignalsRequest) Do(ctx context.Context) (*DisconnectSignalsResult, error) {
	return req.parent.Do(ctx)
}

// DisconnectSignalsResult describe the result format for a
// DisconnectSignalsRequest.
type DisconnectSignalsResult = views.Selection[[]views.Signal, views.SignalInclude]

var methodDisconnectSignals = request.RelationalMethod[DisconnectSignalsResult]{
	APIVersion: apiVersion,
	Method:     "admin.signals.disconnect",
}

// AdminItems gives access to the admin.items methods.
type AdminItems struct {
	h jsonrpc.Handler
}

// Select returns a new request for querying items and related resources. The
// relationships that can be included are "signals" and "organization".
func (r AdminItems) Select(q fields.ResourceQuery) SelectItemsRequest {
	return SelectItemsRequest{
		parent: methodAdminSelectItems.NewRequest(r.h, paramQuery.Value(q), paramSelectFormat),
	}
}

var methodAdminSelectItems = request.RelationalMethod[SelectItemsResult]{
	APIVersion: apiVersion,
	Method:     "admin.items.select",
}

// AdminIntegrations gives access to the admin.integrations methods.
type AdminIntegrations struct {
	h jsonrpc.Handler
}

// Select returns a new request for querying integrations and related resources.
// The relationships that can be included are "signals" and "organization".
func (r AdminIntegrations) Select(q fields.ResourceQuery) SelectIntegrationsRequest {
	return SelectIntegrationsRequest{
		parent: methodSelectIntegrations.NewRequest(r.h, paramQuery.Value(q), paramSelectFormat),
	}
}

// SelectIntegrationsRequest describe an initialized admin.integrations.select
// RPC request with access to a request handler.
type SelectIntegrationsRequest struct {
	parent request.Relational[SelectIntegrationsResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req SelectIntegrationsRequest) Include(relationships ...string) SelectIntegrationsRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// Do performs the request against the server and returns the result.
func (req SelectIntegrationsRequest) Do(ctx context.Context) (*SelectIntegrationsResult, error) {
	return req.parent.Do(ctx)
}

// SelectIntegrationsResult describe the result format for a
// SelectIntegrationsRequest.
type SelectIntegrationsResult = views.Selection[[]views.Integration, views.IntegrationInclude]

var methodSelectIntegrations = request.RelationalMethod[SelectIntegrationsResult]{
	APIVersion: apiVersion,
	Method:     "admin.integrations.select",
}

// ClarifyNamespace gives access to the methods in the clarify namespace.
type ClarifyNamespace struct {
	// Items gives access to the clarify.items methods.
	Items ClarifyItems

	h jsonrpc.Handler
}

// Handler returns the request handler for the namespace.
func (ns ClarifyNamespace) Handler() jsonrpc.Handler {
	return ns.h
}

// ClarifyItems gives access to the clarify.items methods.
type ClarifyItems struct {
	h jsonrpc.Handler
}

// Select returns a new request for querying items and related resources. The
// only relationship that can be included is "organization".
func (r ClarifyItems) Select(q fields.ResourceQuery) SelectItemsRequest {
	return SelectItemsRequest{
		parent: methodSelectItems.NewRequest(r.h, paramQuery.Value(q), paramSelectFormat),
	}
}

// SelectItemsRequest describe an initialized clarify.items.select or
// admin.items.select RPC request with access to a request handler.
type SelectItemsRequest struct {
	parent request.Relational[SelectItemsResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req SelectItemsRequest) Include(relationships ...string) SelectItemsRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// Do performs the request against the server and returns the result.
func (req SelectItemsRequest) Do(ctx context.Context) (*SelectItemsResult, error) {
	return req.parent.Do(ctx)
}

// SelectItemsResult describe the result format for a SelectItemsRequest.
type SelectItemsResult = views.Selection[[]views.Item, views.ItemInclude]

var methodSelectItems = request.RelationalMethod[SelectItemsResult]{
	APIVersion: apiVersion,
	Method:     "clarify.items.select",
}

// DataFrame returns a new request from retrieving raw or aggregated data from
// Clarify. When a data query rollup is specified, data is aggregated using the
// default aggregation methods for each item is used. That is statistical
// aggregation values (count, min, max, sum, avg) for numeric items and a state
// histogram aggregation in seconds (duration spent in each state per bucket)
// for enum items.
func (ns ClarifyNamespace) DataFrame(items fields.ResourceQuery, data fields.DataQuery) DataFrameRequest {
	return DataFrameRequest{
		parent: methodDataFrame.NewRequest(ns.h,
			paramQuery.Value(items),
			paramData.Value(data),
			paramFormat.Value(views.SelectionFormat{
				GroupIncludedByType: true,
			}),
		),
	}
}

// DataFrameRequest describe an initialized clarify.dataFrame RPC request with
// access to a request handler.
type DataFrameRequest struct {
	parent request.Relational[DataFrameResult]
}

// Include returns a request that appends the named relationships to the
// request include list.
func (req DataFrameRequest) Include(relationships ...string) DataFrameRequest {
	req.parent = req.parent.Include(relationships...)
	return req
}

// Do performs the request against the server and returns the result. If the
// server reports issues, the partial result is returned together with an
// ErrPartialResult error.
func (req DataFrameRequest) Do(ctx context.Context) (*DataFrameResult, error) {
	return checkIssues(req.parent.Do(ctx))
}

// DataFrameResult describe the result format for a DataFrameRequest.
type DataFrameResult = views.Selection[views.DataFrame, views.DataFrameInclude]

// checkIssues returns an error if the result meta contains issues.
func checkIssues(res *DataFrameResult, err error) (*DataFrameResult, error) {
	if err != nil {
		return nil, err
	}
	issues := PathErrors(res.Meta.Issues)
	if len(res.Meta.PathErrors) > 0 {
		issues = make(PathErrors)
		for _, pe := range res.Meta.PathErrors {
			issues[pe.Path] = append(issues[pe.Path], pe.Error)
		}
	}
	if len(issues) > 0 {
		return res, joinErrors(ErrPartialResult, issues, ": ")
	}
	return res, nil
}

var methodDataFrame = request.RelationalMethod[DataFrameResult]{
	APIVersion: apiVersion,
	Method:     "clarify.dataFrame",
}

// Evaluate returns a new request for retrieving aggregated data from Clarify
// and perform calculations.
func (ns ClarifyNamespace) Evaluate(data fields.DataQuery) EvaluateRequest {
	return EvaluateRequest{
		data: data,
		h:    ns.h,
	}
}

func (er EvaluateRequest) Items(items ...fields.EvaluateItem) EvaluateRequest {
	newItems := make([]fields.EvaluateItem, 0, len(er.items)+len(items))
	newItems = append(append(newItems, er.items...), items...)
	er.items = newItems

	return er
}

func (er EvaluateRequest) Groups(groups ...fields.EvaluateGroup) EvaluateRequest {
	newGroups := make([]fields.EvaluateGroup, 0, len(er.groups)+len(groups))
	newGroups = append(append(newGroups, er.groups...), groups...)
	er.groups = newGroups

	return er
}

func (er EvaluateRequest) Calculations(calculations ...fields.Calculation) EvaluateRequest {
	newCalculations := make([]fields.Calculation, 0, len(er.calculations)+len(calculations))
	newCalculations = append(append(newCalculations, er.calculations...), calculations...)
	er.calculations = newCalculations

	return er
}

func (er EvaluateRequest) Include(relationships ...string) EvaluateRequest {
	newRelationships := make([]string, 0, len(er.relationships)+len(relationships))
	newRelationships = append(append(newRelationships, er.relationships...), relationships...)
	er.relationships = newRelationships

	return er
}

// Format sets the result format.
//
// Deprecated: The format is set by Do, and issues are returned as an
// ErrPartialResult error.
func (er EvaluateRequest) Format(format views.SelectionFormat) EvaluateRequest {
	er.format = format

	return er
}

// Do performs the request against the server and returns the result. If the
// server reports issues, the partial result is returned together with an
// ErrPartialResult error.
func (er EvaluateRequest) Do(ctx context.Context) (*EvaluateResult, error) {
	method, err := er.method()
	if err != nil {
		return nil, err
	}

	groups := er.groups
	if method == methodEvaluateGroupQuery {
		// This version has no group filter. A group without a query matches all
		// items, so send the default query.
		groups = slices.Clone(groups)
		for i, g := range groups {
			groups[i].Query = g.Query.Limit(g.Query.GetLimit())
		}
	}

	// EvaluateResult can only decode this format.
	format := er.format
	format.DataAsArray = false
	format.GroupIncludedByType = true
	format.FlattenResourceFields = false

	r := method.NewRequest(er.h,
		paramData.Value(er.data),
		paramItems.Value(er.items),
		paramGroups.Value(groups),
		paramCalculations.Value(er.calculations),
		paramFormat.Value(format)).
		Include(er.relationships...)

	return checkIssues(r.Do(ctx))
}

// method returns the method for the API version that the groups need. API v1.2
// rejects a group query, and the version before it rejects a group filter and
// engUnit. A request with both would fail in each version, so return an error
// that tells what to use.
func (er EvaluateRequest) method() (request.RelationalMethod[EvaluateResult], error) {
	i := slices.IndexFunc(er.groups, func(g fields.EvaluateGroup) bool { return !g.Query.IsZero() })
	if i < 0 {
		return methodEvaluate, nil
	}
	if slices.ContainsFunc(er.groups, func(g fields.EvaluateGroup) bool { return !g.Filter.IsZero() || g.EngUnit != "" }) ||
		slices.ContainsFunc(er.items, func(item fields.EvaluateItem) bool { return item.EngUnit != "" }) ||
		slices.ContainsFunc(er.calculations, func(c fields.Calculation) bool { return c.EngUnit != "" }) {
		return methodEvaluate, fmt.Errorf("%w: groups[%d].Query is deprecated and cannot be combined with Filter or EngUnit, use Filter instead", ErrBadRequest, i)
	}
	return methodEvaluateGroupQuery, nil
}

// EvaluateRequest describe an initialized clarify.evaluate RPC request with
// access to a request handler.
type EvaluateRequest struct {
	data          fields.DataQuery
	items         []fields.EvaluateItem
	groups        []fields.EvaluateGroup
	calculations  []fields.Calculation
	relationships []string
	format        views.SelectionFormat
	h             jsonrpc.Handler
}

// EvaluateResult describe the result format for a EvaluateRequest.
type EvaluateResult = views.Selection[views.DataFrame, views.DataFrameInclude]

var methodEvaluate = request.RelationalMethod[EvaluateResult]{
	APIVersion: apiVersion,
	Method:     "clarify.evaluate",
}

var methodEvaluateGroupQuery = request.RelationalMethod[EvaluateResult]{
	APIVersion: apiVersionGroupQuery,
	Method:     "clarify.evaluate",
}
