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

package views

// Integration describe the select view for an integration. The API does not
// return created and updated times for integrations.
type Integration = Resource[IntegrationAttributes, IntegrationRelationships]

// IntegrationInclude describe the resources that can be included when selecting
// integrations.
type IntegrationInclude struct {
	Organizations []Organization `json:"organizations,omitempty"`
	Signals       []Signal       `json:"signals,omitempty"`
}

// IntegrationAttributes contains attributes for the integration select view.
type IntegrationAttributes struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// IntegrationRelationships declare the available relationships for the
// integration model.
type IntegrationRelationships struct {
	Organization ToOne  `json:"organization"`
	Signals      ToMany `json:"signals"`
}
