package versionpublisherhttp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapi"
)

// Объявление баз (DB-03) уезжает как есть: переменная — только если объявлена.
func TestBuildFormToAPI_Databases(t *testing.T) {
	form := &entities.FormDeclaration{
		Processes: []entities.ProcessForm{{Name: "server", Listen: 8080}},
		Databases: []entities.DatabaseForm{
			{Name: "main", Engine: "postgres", Server: "paas-postgres"},
			{Name: "reports", Engine: "postgres", Server: "paas-postgres", Variable: "REPORTS_DSN"},
		},
	}

	body := buildFormToAPI(form)

	require.NotNil(t, body.Databases)
	databases := *body.Databases
	require.Len(t, databases, 2)
	assert.Equal(t, platformapi.DatabaseFormBody{Name: "main", Engine: platformapi.Postgres, Server: "paas-postgres"}, databases[0])
	require.NotNil(t, databases[1].Variable)
	assert.Equal(t, "REPORTS_DSN", *databases[1].Variable)
}

// Объявление бакетов (OBJ-06): безымянный бакет остаётся с пустым именем.
func TestBuildFormToAPI_Buckets(t *testing.T) {
	form := &entities.FormDeclaration{
		Processes: []entities.ProcessForm{{Name: "server", Listen: 8080}},
		Buckets: []entities.BucketForm{
			{Server: "prod-s3", Size: "20Gi"},
			{Name: "media", Server: "prod-s3", Size: "5Gi"},
		},
	}

	body := buildFormToAPI(form)

	require.NotNil(t, body.Buckets)
	assert.Equal(t, []platformapi.BucketFormBody{
		{Server: "prod-s3", Size: "20Gi"},
		{Name: "media", Server: "prod-s3", Size: "5Gi"},
	}, *body.Buckets)
}

// Верхнеуровневые переменные и реплики едут как объявлены, порядок переменных
// детерминирован.
func TestBuildFormToAPI_VariablesAndReplicas(t *testing.T) {
	form := &entities.FormDeclaration{
		Processes: []entities.ProcessForm{{Name: "server", Listen: 8080}},
		Variables: map[string]string{"Z_VAR": "z", "A_VAR": "a"},
		Replicas:  2,
	}

	body := buildFormToAPI(form)

	require.NotNil(t, body.Variables)
	assert.Equal(t, []platformapi.FormVariableBody{
		{Name: "A_VAR", Value: "a"},
		{Name: "Z_VAR", Value: "z"},
	}, *body.Variables)
	require.NotNil(t, body.Replicas)
	assert.Equal(t, int64(2), *body.Replicas)
}

func TestBuildFormToAPI_WithoutDatabases(t *testing.T) {
	body := buildFormToAPI(&entities.FormDeclaration{Processes: []entities.ProcessForm{{Name: "server"}}})

	assert.Nil(t, body.Databases)
	assert.Nil(t, body.Buckets)
	assert.Nil(t, body.Variables)
	assert.Nil(t, body.Replicas)
}

// Внутренние именованные порты (DEP-24) едут как есть; без них поле не
// отправляется — старый edge принял бы лишнее поле за ошибку формы.
func TestBuildFormToAPI_Ports(t *testing.T) {
	body := buildFormToAPI(&entities.FormDeclaration{Processes: []entities.ProcessForm{
		{Name: "server", Listen: 8080, Ports: map[string]int{"admin": 4434, "metrics": 8003}},
		{Name: "worker"},
	}})

	require.NotNil(t, body.Processes[0].Ports)
	assert.Equal(t, map[string]int64{"admin": 4434, "metrics": 8003}, *body.Processes[0].Ports)
	assert.Nil(t, body.Processes[1].Ports)
}

func TestBuildFormToAPI_Routes(t *testing.T) {
	body := buildFormToAPI(&entities.FormDeclaration{Processes: []entities.ProcessForm{
		{Name: "web", Listen: 8080, Zone: "main", Streaming: true, Ports: map[string]int{"mcp": 8081},
			CORS:   entities.RouteCORS{Origins: []string{"https://app.example.com"}, Headers: []string{"traceparent"}},
			Routes: []entities.RouteForm{{Port: "mcp", Zone: "main", Prefix: "mcp", Streaming: true}}},
		{Name: "worker"},
	}})

	require.NotNil(t, body.Processes[0].Streaming)
	assert.True(t, *body.Processes[0].Streaming)
	require.NotNil(t, body.Processes[0].Routes)
	routes := *body.Processes[0].Routes
	require.Len(t, routes, 1)
	assert.Equal(t, "mcp", routes[0].Port)
	assert.Equal(t, "main", routes[0].Zone)
	assert.Equal(t, "mcp", *routes[0].Prefix)
	assert.True(t, *routes[0].Streaming)
	assert.Nil(t, body.Processes[1].Streaming)
	assert.Nil(t, body.Processes[1].Routes)
	require.NotNil(t, body.Processes[0].Cors)
	assert.Equal(t, []string{"https://app.example.com"}, body.Processes[0].Cors.Origins)
	assert.Equal(t, []string{"traceparent"}, *body.Processes[0].Cors.Headers)
	assert.Nil(t, routes[0].Cors)
	assert.Nil(t, body.Processes[1].Cors)
}

func TestBuildFormToAPI_Aliases(t *testing.T) {
	body := buildFormToAPI(&entities.FormDeclaration{Processes: []entities.ProcessForm{
		{Name: "web", Listen: 8080, Zone: "old", Prefix: "api", Ports: map[string]int{"mcp": 8081},
			Aliases: []entities.RouteAlias{{Zone: "new", Prefix: "api"}, {Zone: "new"}},
			Routes: []entities.RouteForm{{Port: "mcp", Zone: "old", Prefix: "mcp",
				Aliases: []entities.RouteAlias{{Zone: "new", Prefix: "mcp"}}}}},
		{Name: "worker"},
	}})

	require.NotNil(t, body.Processes[0].Aliases)
	aliases := *body.Processes[0].Aliases
	require.Len(t, aliases, 2)
	assert.Equal(t, "new", aliases[0].Zone)
	assert.Equal(t, "api", *aliases[0].Prefix)
	assert.Nil(t, aliases[1].Prefix, "an empty prefix is not sent")
	routeAliases := *(*body.Processes[0].Routes)[0].Aliases
	require.Len(t, routeAliases, 1)
	assert.Equal(t, "mcp", *routeAliases[0].Prefix)
	assert.Nil(t, body.Processes[1].Aliases)
}

func TestBuildFormToAPI_Access(t *testing.T) {
	body := buildFormToAPI(&entities.FormDeclaration{Processes: []entities.ProcessForm{
		{Name: "web", Listen: 8080, Ports: map[string]int{"mcp": 8081},
			Access: []entities.RouteAccess{
				{Paths: []string{"/api/**"}, Methods: []string{"GET"}, Sources: []string{"paas"}},
				{Paths: []string{"/registry/token"}, Passthrough: true},
			},
			Routes: []entities.RouteForm{{Port: "mcp", Zone: "main", Access: []entities.RouteAccess{{Paths: []string{"/**"}, Anonymous: true}}}}},
		{Name: "worker"},
	}})

	require.NotNil(t, body.Processes[0].Access)
	rule := (*body.Processes[0].Access)[0]
	assert.Equal(t, []string{"/api/**"}, rule.Paths)
	assert.Equal(t, []string{"GET"}, *rule.Methods)
	assert.Equal(t, []string{"paas"}, *rule.Sources)
	assert.Nil(t, rule.Anonymous)
	assert.Nil(t, rule.Passthrough, "not declared — the field is not sent")

	passed := (*body.Processes[0].Access)[1]
	assert.True(t, *passed.Passthrough)
	assert.Nil(t, passed.Sources)
	assert.Nil(t, passed.Anonymous)

	routeRule := (*(*body.Processes[0].Routes)[0].Access)[0]
	assert.Nil(t, routeRule.Sources)
	assert.True(t, *routeRule.Anonymous)
	assert.Nil(t, body.Processes[1].Access, "no rules — the field is not sent")
}
