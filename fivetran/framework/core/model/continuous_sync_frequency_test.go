package model

import (
	"context"
	"testing"

	"github.com/fivetran/go-fivetran/connections"
	"github.com/fivetran/go-fivetran/groups"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDatasourceSyncFrequencyPreservesZeroAndNull(t *testing.T) {
	zero := 0
	positive := 60

	t.Run("connection", func(t *testing.T) {
		response := connections.DetailsWithCustomConfigNoTestsResponse{}
		response.Data.Service = "google_sheets"
		response.Data.SyncFrequency = &zero

		var datasource ConnectionDatasourceModel
		datasource.ReadFromResponse(response)
		assertSyncFrequencyValue(t, datasource.SyncFrequency, 0)

		response.Data.SyncFrequency = nil
		datasource.ReadFromResponse(response)
		assertSyncFrequencyNull(t, datasource.SyncFrequency)
	})

	t.Run("connector", func(t *testing.T) {
		response := connections.DetailsWithCustomConfigNoTestsResponse{}
		response.Data.Service = "google_sheets"
		response.Data.SyncFrequency = &zero

		var datasource ConnectorDatasourceModel
		datasource.ReadFromResponseIntoDataSource(response)
		assertSyncFrequencyValue(t, datasource.SyncFrequency, 0)

		response.Data.SyncFrequency = nil
		datasource.ReadFromResponseIntoDataSource(response)
		assertSyncFrequencyNull(t, datasource.SyncFrequency)
	})

	t.Run("connections and connectors", func(t *testing.T) {
		response := connections.ConnectionsListResponse{}
		response.Data.Items = []connections.DetailsResponseDataCommon{
			{ID: "zero", SyncFrequency: &zero},
			{ID: "null", SyncFrequency: nil},
			{ID: "positive", SyncFrequency: &positive},
		}

		var connectionsModel Connections
		connectionsModel.ReadFromResponse(context.Background(), response)
		assertSetSyncFrequencies(t, connectionsModel.Connections, map[string]*int{
			"zero":     intPointer(0),
			"null":     nil,
			"positive": intPointer(60),
		})

		var connectorsModel Connectors
		connectorsModel.ReadFromResponse(context.Background(), response)
		assertSetSyncFrequencies(t, connectorsModel.Connectors, map[string]*int{
			"zero":     intPointer(0),
			"null":     nil,
			"positive": intPointer(60),
		})
	})

	t.Run("group connections and connectors", func(t *testing.T) {
		response := groups.GroupListConnectionsResponse{}
		response.Data.Items = []connections.DetailsResponseDataCommon{
			{ID: "zero", SyncFrequency: &zero},
			{ID: "null", SyncFrequency: nil},
			{ID: "positive", SyncFrequency: &positive},
		}

		var connectionsModel GroupConnections
		connectionsModel.ReadFromResponse(context.Background(), response)
		assertSetSyncFrequencies(t, connectionsModel.Connections, map[string]*int{
			"zero":     intPointer(0),
			"null":     nil,
			"positive": intPointer(60),
		})

		var connectorsModel GroupConnectors
		connectorsModel.ReadFromResponse(context.Background(), response)
		assertSetSyncFrequencies(t, connectorsModel.Connectors, map[string]*int{
			"zero":     intPointer(0),
			"null":     nil,
			"positive": intPointer(60),
		})
	})
}

func assertSetSyncFrequencies(t *testing.T, value types.Set, expected map[string]*int) {
	t.Helper()

	actual := make(map[string]types.Int64, len(expected))
	for _, element := range value.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			t.Fatalf("set element has type %T, want types.Object", element)
		}
		attributes := object.Attributes()
		id := attributes["id"].(types.String).ValueString()
		actual[id] = attributes["sync_frequency"].(types.Int64)
	}
	if len(actual) != len(expected) {
		t.Fatalf("set has %d items, want %d", len(actual), len(expected))
	}
	for id, want := range expected {
		got, ok := actual[id]
		if !ok {
			t.Fatalf("set is missing item %q", id)
		}
		if want == nil {
			assertSyncFrequencyNull(t, got)
			continue
		}
		assertSyncFrequencyValue(t, got, int64(*want))
	}
}

func assertSyncFrequencyValue(t *testing.T, got types.Int64, want int64) {
	t.Helper()
	if got.IsNull() || got.IsUnknown() || got.ValueInt64() != want {
		t.Fatalf("sync_frequency = %#v, want %d", got, want)
	}
}

func assertSyncFrequencyNull(t *testing.T, got types.Int64) {
	t.Helper()
	if !got.IsNull() {
		t.Fatalf("sync_frequency = %#v, want null", got)
	}
}

func intPointer(value int) *int {
	return &value
}
