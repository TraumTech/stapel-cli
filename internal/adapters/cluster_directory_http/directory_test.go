package clusterdirectoryhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestListClustersReadsSecondAPIVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v2/organizations/current/clusters", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"clusters":[
			{"id":"c1","name":"eu","endpoint":"https://a","last_contact_at":"2026-12-22T02:33:25Z","topology":"CLUSTER_TOPOLOGY_REGIONAL"},
			{"id":"c2","name":"silent","endpoint":"https://b","last_contact_at":"","topology":"CLUSTER_TOPOLOGY_ZONAL"}]}`))
	}))
	defer server.Close()

	directory, err := New(server.URL, server.Client())
	require.NoError(t, err)

	clusters, err := directory.ListClusters(context.Background())

	require.NoError(t, err)
	require.Equal(t, []entities.ConnectedCluster{
		{ID: "c1", Name: "eu", Endpoint: "https://a", Connected: true, Topology: entities.ClusterTopologyRegional},
		{ID: "c2", Name: "silent", Endpoint: "https://b", Connected: false, Topology: entities.ClusterTopologyZonal},
	}, clusters)
}
