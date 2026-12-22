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

package test

import (
	"context"
	"testing"

	"github.com/clarify/clarify-go/fields"
)

func TestAdminSelect(t *testing.T) {
	ctx := context.Background()
	creds := credentialsFromEnv(t)
	client := creds.Client(ctx)
	a := TestArgs{
		ctx:         ctx,
		integration: creds.Integration,
		client:      client,
		prefix:      prefixFromTestName(),
	}

	mustApplyTestArgs(a, onlyError(insertDefault), onlyError(saveSignalsDefault), onlyError(publishSignalsDefault))

	t.Run("items", func(t *testing.T) {
		result, err := client.Admin().Items.Select(annotationQuery(a.prefix)).Include("signals", "organization").Do(ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if len(result.Data) == 0 {
			t.Errorf("Expected at least one item")
		}
		if len(result.Included.Signals) == 0 {
			t.Errorf("Expected at least one included signal")
		}
		if got, want := len(result.Included.Organizations), 1; got != want {
			t.Errorf("Unexpected number of included organizations:\n got: %d\nwant: %d", got, want)
		}
	})

	t.Run("integrations", func(t *testing.T) {
		q := fields.Query().Where(fields.CompareField("id", fields.Equal(a.integration)))
		result, err := client.Admin().Integrations.Select(q).Include("organization").Do(ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if len(result.Data) != 1 || result.Data[0].ID != a.integration {
			t.Errorf("Unexpected integrations: %+v", result.Data)
		}
		if got, want := len(result.Included.Organizations), 1; got != want {
			t.Errorf("Unexpected number of included organizations:\n got: %d\nwant: %d", got, want)
		}
	})
}

// TestDryRun only uses dry run, so the test does not disconnect any signals.
func TestDryRun(t *testing.T) {
	ctx := context.Background()
	creds := credentialsFromEnv(t)
	client := creds.Client(ctx)
	a := TestArgs{
		ctx:         ctx,
		integration: creds.Integration,
		client:      client,
		prefix:      prefixFromTestName(),
	}

	mustApplyTestArgs(a, onlyError(insertDefault), onlyError(saveSignalsDefault), onlyError(publishSignalsDefault))

	q := annotationQuery(a.prefix).Limit(1)
	before, err := client.Admin().Signals.Select(a.integration, q).Do(ctx)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(before.Data) != 1 {
		t.Fatalf("Unexpected number of signals:\n got: %d\nwant: 1", len(before.Data))
	}
	signalID, itemID := before.Data[0].ID, before.Data[0].Relationships.Item.Data.ID
	q = fields.Query().Where(fields.CompareField("id", fields.Equal(signalID)))

	t.Run("connect", func(t *testing.T) {
		result, err := client.Admin().Signals.Connect(a.integration, itemID, q).DryRun(true).Do(ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if len(result.Data) != 1 || result.Data[0].ID != signalID {
			t.Errorf("Unexpected signals: %+v", result.Data)
		}
	})

	t.Run("disconnect", func(t *testing.T) {
		result, err := client.Admin().Signals.Disconnect(a.integration, q).DryRun(true).Do(ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if len(result.Data) != 1 || result.Data[0].ID != signalID {
			t.Errorf("Unexpected signals: %+v", result.Data)
		}
		after, err := client.Admin().Signals.Select(a.integration, q).Do(ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if len(after.Data) != 1 || after.Data[0].Relationships.Item.Data.ID != itemID {
			t.Errorf("Expected the signal to stay connected, got: %+v", after.Data)
		}
	})
}
