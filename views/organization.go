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

// Organization describe the view for an organization that is included as a
// relationship from another resource.
type Organization = Resource[OrganizationAttributes, OrganizationRelationships]

// OrganizationAttributes contains attributes for the organization view.
type OrganizationAttributes struct {
	Name string `json:"name"`
}

// OrganizationRelationships declare the available relationships for the
// organization model.
type OrganizationRelationships struct{}
