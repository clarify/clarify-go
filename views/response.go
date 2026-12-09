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

package views

// SaveSummary holds the identity of a resource, and describes weather it was
// updated or created due to your operation.
type SaveSummary struct {
	ID      string `json:"id"`
	Created bool   `json:"created"`
	Updated bool   `json:"updated"`
}

// CreateSummary holds the identity of a resource, and describes weather it was
// created due to your operation.
type CreateSummary struct {
	ID      string `json:"id"`
	Created bool   `json:"created"`
}

// Selection holds resource selection results.
type Selection[D, I any] struct {
	Meta     SelectionMeta `json:"meta"`
	Data     D             `json:"data"`
	Included I             `json:"included"`
}

// SelectionMeta contains top-level meta information about a resource
// selection.
type SelectionMeta struct {
	Total  int             `json:"total"`
	Format SelectionFormat `json:"format"`

	// Issues and PathErrors are returned by the data methods only, and are
	// mutually exclusive based on the UsePathErrors format value.
	Issues     map[string][]string `json:"issues,omitempty"`
	PathErrors []PathError         `json:"pathErrors,omitempty"`
}

// PathError describes one error for one request parameter path. Issues groups
// several errors per path, while PathErrors lists each error separately.
type PathError struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// SelectionFormat contains configuration for how a resource selection is
// formatted.
type SelectionFormat struct {
	DataAsArray         bool `json:"dataAsArray"`
	GroupIncludedByType bool `json:"groupIncludedByType"`

	// Fields added in API v1.2. UsePathErrors is part of the data format, and
	// is returned by the data methods only. All are omitempty to retain the
	// server-side defaults when unset.
	FlattenResourceFields     bool `json:"flattenResourceFields,omitempty"`
	IncludeResourceHashFields bool `json:"includeResourceHashFields,omitempty"`
	UsePathErrors             bool `json:"usePathErrors,omitempty"`
}
