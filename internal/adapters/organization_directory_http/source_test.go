package organizationdirectoryhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestOrganizations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v2/organizations", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"organizations":[
			{"id":"01a1c844-7e5a-7607-bb8a-58485a1fd1c8","name":"NomadVisa","personal_user_id":"00000000-0000-0000-0000-000000000000"},
			{"id":"01a1c844-7e5a-7607-bb8a-58485a1fd1c9","name":"Personal organization","personal_user_id":"0cd08ebd-05ba-47fd-94a3-bde09504fc20"}],
			"current_organization_id":"01a1c844-7e5a-7607-bb8a-58485a1fd1c9"}`))
	}))
	defer srv.Close()
	source, err := New(srv.URL, srv.Client())
	require.NoError(t, err)

	got, err := source.Organizations(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []entities.Organization{
		{ID: "01a1c844-7e5a-7607-bb8a-58485a1fd1c8", Name: "NomadVisa"},
		{ID: "01a1c844-7e5a-7607-bb8a-58485a1fd1c9", Name: "Personal organization", Personal: true},
	}, got)
}

func TestOrganizations_Refused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"detail":"access denied"}`))
	}))
	defer srv.Close()
	source, err := New(srv.URL, srv.Client())
	require.NoError(t, err)

	_, err = source.Organizations(context.Background())

	assert.ErrorContains(t, err, "access denied")
}
