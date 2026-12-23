// Copyright 2023-2024 Searis AS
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

package fields

import (
	"encoding"
	"encoding/json"
	"fmt"
)

const (
	TimeAggregationDefault TimeAggregation = iota
	TimeAggregationCount
	TimeAggregationMin
	TimeAggregationMax
	TimeAggregationSum
	TimeAggregationAvg
	TimeAggregationSeconds
	TimeAggregationPercent
	TimeAggregationRate
)

type TimeAggregation uint8

const (
	GroupAggregationDefault GroupAggregation = iota
	GroupAggregationCount
	GroupAggregationMin
	GroupAggregationMax
	GroupAggregationSum
	GroupAggregationAvg
)

type GroupAggregation uint8

var (
	_ encoding.TextMarshaler   = TimeAggregation(0)
	_ encoding.TextUnmarshaler = (*TimeAggregation)(nil)
)

func (m TimeAggregation) String() string {
	b, err := m.MarshalText()
	if err != nil {
		return "%(INVALID)!"
	}
	return string(b)
}

func (m TimeAggregation) MarshalText() ([]byte, error) {
	switch m {
	case TimeAggregationDefault:
		return nil, nil
	case TimeAggregationCount:
		return []byte("count"), nil
	case TimeAggregationMin:
		return []byte("min"), nil
	case TimeAggregationMax:
		return []byte("max"), nil
	case TimeAggregationSum:
		return []byte("sum"), nil
	case TimeAggregationAvg:
		return []byte("avg"), nil
	case TimeAggregationSeconds:
		return []byte("state-seconds"), nil
	case TimeAggregationPercent:
		return []byte("state-percent"), nil
	case TimeAggregationRate:
		return []byte("state-rate"), nil
	}
	return nil, fmt.Errorf("bad aggregation method")
}

func (m *TimeAggregation) UnmarshalText(data []byte) error {
	switch string(data) {
	case "":
		*m = TimeAggregationDefault
	case "count":
		*m = TimeAggregationCount
	case "min":
		*m = TimeAggregationMin
	case "max":
		*m = TimeAggregationMax
	case "sum":
		*m = TimeAggregationSum
	case "avg":
		*m = TimeAggregationAvg
	case "state-seconds", "state-histogram-seconds":
		*m = TimeAggregationSeconds
	case "state-percent", "state-histogram-percent":
		*m = TimeAggregationPercent
	case "state-rate", "state-histogram-rate":
		*m = TimeAggregationRate
	default:
		return fmt.Errorf("bad aggregation method")
	}
	return nil
}

func (m GroupAggregation) MarshalText() ([]byte, error) {
	switch m {
	case GroupAggregationDefault:
		return nil, nil
	case GroupAggregationCount:
		return []byte("count"), nil
	case GroupAggregationMin:
		return []byte("min"), nil
	case GroupAggregationMax:
		return []byte("max"), nil
	case GroupAggregationSum:
		return []byte("sum"), nil
	case GroupAggregationAvg:
		return []byte("avg"), nil
	}
	return nil, fmt.Errorf("bad aggregation method")
}

func (m *GroupAggregation) UnmarshalText(data []byte) error {
	switch string(data) {
	case "":
		*m = GroupAggregationDefault
	case "count":
		*m = GroupAggregationCount
	case "min":
		*m = GroupAggregationMin
	case "max":
		*m = GroupAggregationMax
	case "sum":
		*m = GroupAggregationSum
	case "avg":
		*m = GroupAggregationAvg
	default:
		return fmt.Errorf("bad aggregation method")
	}
	return nil
}

// EvaluateItem describes how to aggregate data from a single item.
type EvaluateItem struct {
	Alias           string          `json:"alias,omitempty"`
	ID              string          `json:"id,omitempty"`
	TimeAggregation TimeAggregation `json:"timeAggregation,omitempty"`
	State           int             `json:"state"`
	Lead            int             `json:"lead,omitempty"`
	Lag             int             `json:"lag,omitempty"`

	// EngUnit overrides the engineering unit of the item. The unit is used by
	// formulas that read a series as a duration.
	EngUnit string `json:"engUnit,omitempty"`
}

// EvaluateGroup describes how to aggregate data from a group of items.
type EvaluateGroup struct {
	Alias string `json:"alias,omitempty"`

	// Filter describes which items to include in the group. An empty filter
	// matches all items. The server returns an error if a request matches more
	// than 50 different items.
	Filter ResourceFilter `json:"filter"`

	// Query describes which items to include in the group. A request with a
	// query uses the API version from before v1.2, and cannot be combined with
	// Filter or EngUnit.
	//
	// Deprecated: Use Filter. Query only works as long as the server supports
	// the API version from before v1.2.
	Query ResourceQuery `json:"query"`

	TimeAggregation  TimeAggregation  `json:"timeAggregation,omitempty"`
	GroupAggregation GroupAggregation `json:"groupAggregation,omitempty"`
	State            int              `json:"state"`
	Lead             int              `json:"lead,omitempty"`
	Lag              int              `json:"lag,omitempty"`

	// EngUnit overrides the engineering unit of the items. The default is the
	// unit of the items when all of them have the same unit.
	EngUnit string `json:"engUnit,omitempty"`
}

var (
	_ json.Marshaler = EvaluateItem{}
	_ json.Marshaler = EvaluateGroup{}
)

func (ei EvaluateItem) MarshalJSON() ([]byte, error) {
	type encType EvaluateItem

	return json.Marshal(struct {
		encType
		State *int `json:"state,omitempty"`
	}{
		encType: encType(ei),
		State:   encodeState(ei.TimeAggregation, ei.State),
	})
}

func (eg EvaluateGroup) MarshalJSON() ([]byte, error) {
	type encType EvaluateGroup

	v := struct {
		encType
		Filter *ResourceFilter `json:"filter,omitempty"`
		Query  *ResourceQuery  `json:"query,omitempty"`
		State  *int            `json:"state,omitempty"`
	}{
		encType: encType(eg),
		State:   encodeState(eg.TimeAggregation, eg.State),
	}
	if !eg.Query.IsZero() {
		v.Query = &eg.Query
	}
	if eg.Query.IsZero() || !eg.Filter.IsZero() {
		v.Filter = &eg.Filter
	}
	return json.Marshal(v)
}

// encodeState returns the state for the methods that use it, or nil.
func encodeState(m TimeAggregation, state int) *int {
	switch m {
	case TimeAggregationSeconds, TimeAggregationPercent, TimeAggregationRate:
		return &state
	default:
		return nil
	}
}

// Calculation describes a formula that can use items, groups and previous
// calculations.
type Calculation struct {
	Alias   string `json:"alias"`
	Formula string `json:"formula"`

	// EngUnit overrides the engineering unit of the result.
	EngUnit string `json:"engUnit,omitempty"`
}
