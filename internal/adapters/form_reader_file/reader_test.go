package formreaderfile

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestReadForm(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte(`
listen = 9090
command = ["./app", "serve"]
cpu = "100m"
memory = "128Mi"
streaming = true

[ports]
admin = 4434
metrics = 8003
`), 0o644))

	form, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	require.NotNil(t, form)
	assert.Equal(t, 9090, form.Listen)
	assert.Equal(t, []string{"./app", "serve"}, form.Command)
	assert.Equal(t, "100m", form.CPU)
	assert.Equal(t, "128Mi", form.Memory)
	assert.Equal(t, map[string]int{"admin": 4434, "metrics": 8003}, form.Ports)
	assert.True(t, form.Streaming)
}

// Отсутствие paas.toml — штатная ветка «формы нет», не ошибка.
func TestReadFormMissingFile(t *testing.T) {
	form, err := New().Read(context.Background(), filepath.Join(t.TempDir(), "paas.toml"))

	require.NoError(t, err)
	assert.Nil(t, form)
}

func TestReadFormBadTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte("[ports"), 0o644))

	_, err := New().Read(context.Background(), path)

	assert.Error(t, err)
}

// Единый манифест: paas.toml без полей процесса и значений формы (только
// [service]/deps) — это «формы нет», а не пустая форма, требующая образ.
func TestReadFormManifestWithoutForm(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte("[service]\nname = \"svc\"\n"), 0o644))

	form, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	assert.Nil(t, form)
}

// Объявление баз (DB-03) читается как есть: список [[databases]]; правила — у
// платформы.
func TestReadFormDatabases(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte(`
listen = 9090

[[databases]]
name = "main"
engine = "postgres"
server = "paas-postgres"

[[databases]]
name = "reports"
engine = "postgres"
server = "paas-postgres"
variable = "REPORTS_DSN"
`), 0o600))

	declaration, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	require.NotNil(t, declaration)
	assert.Equal(t, 9090, declaration.Listen)
	assert.Equal(t, []entities.DatabaseForm{
		{Name: "main", Engine: "postgres", Server: "paas-postgres"},
		{Name: "reports", Engine: "postgres", Server: "paas-postgres", Variable: "REPORTS_DSN"},
	}, declaration.Databases)
}

// Объявление бакетов (OBJ-06) читается как есть: безымянный бакет остаётся
// с пустым именем.
func TestReadFormBuckets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte(`
listen = 9090

[[buckets]]
server = "prod-s3"
size = "20Gi"

[[buckets]]
name = "media"
server = "prod-s3"
size = "5Gi"
`), 0o600))

	declaration, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	require.NotNil(t, declaration)
	assert.Equal(t, []entities.BucketForm{
		{Server: "prod-s3", Size: "20Gi"},
		{Name: "media", Server: "prod-s3", Size: "5Gi"},
	}, declaration.Buckets)
}

// Верхнеуровневые replicas и [variables] читаются как объявлены (DEP-14/15).
func TestReadFormVariablesAndReplicas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte(`
replicas = 2
listen = 9090

[variables]
LOG_LEVEL = "warn"
REGION = "ru"
`), 0o600))

	declaration, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	require.NotNil(t, declaration)
	assert.Equal(t, map[string]string{"LOG_LEVEL": "warn", "REGION": "ru"}, declaration.Variables)
	assert.Equal(t, 2, declaration.Replicas)

	form := declaration.Resolve()
	assert.Equal(t, []entities.FormVariable{
		{Name: "LOG_LEVEL", Value: "warn"},
		{Name: "REGION", Value: "ru"},
	}, form.Variables)
	assert.Equal(t, 2, form.Replicas)
	assert.Equal(t, 9090, form.Listen)
}

// Правила доступа и CORS слушающего порта (TRA-518, TRA-524).
func TestReadFormAccessAndCORS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte(`
listen = 8080
command = ["/app"]

[[access]]
paths = ["/docs", "/schemas/**"]
methods = ["GET"]
anonymous = true

[[access]]
paths = ["/registry/token"]
methods = ["GET"]
passthrough = true

[cors]
origins = ["https://app.example.com"]
headers = ["traceparent", "X-Request-Id"]
`), 0o644))

	form, err := New().Read(context.Background(), path)

	require.NoError(t, err)
	require.NotNil(t, form)
	assert.Equal(t, []entities.RouteAccess{
		{Paths: []string{"/docs", "/schemas/**"}, Methods: []string{"GET"}, Anonymous: true},
		{Paths: []string{"/registry/token"}, Methods: []string{"GET"}, Passthrough: true},
	}, form.Access)
	assert.Equal(t, entities.RouteCORS{Origins: []string{"https://app.example.com"}, Headers: []string{"traceparent", "X-Request-Id"}}, form.CORS)
}

// TRA-555/AC-1…AC-3: без явного пути форма берётся из stapel.toml, при его
// отсутствии — из прежнего paas.toml.
func TestReadFormResolvesServiceFile(t *testing.T) {
	form := func(name string) []byte {
		return []byte("cpu = \"" + name + "\"\ncommand = [\"/app\"]\n")
	}
	cases := map[string]struct {
		files map[string]string
		want  string
	}{
		"stapel.toml":      {files: map[string]string{"stapel.toml": "current"}, want: "current"},
		"legacy paas.toml": {files: map[string]string{"paas.toml": "former"}, want: "former"},
		"both files":       {files: map[string]string{"stapel.toml": "current", "paas.toml": "former"}, want: "current"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			for file, cpu := range tc.files {
				require.NoError(t, os.WriteFile(file, form(cpu), 0o644))
			}
			got, err := New().Read(context.Background(), "")
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.want, got.CPU)
		})
	}
}

func TestReadFormNoServiceFile(t *testing.T) {
	t.Chdir(t.TempDir())
	got, err := New().Read(context.Background(), "")
	require.NoError(t, err)
	assert.Nil(t, got)
}

// TRA-554/AC-1: незнакомый ключ формы — ошибка чтения, а не молчаливый пропуск.
func TestReadFormUnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "paas.toml")
	require.NoError(t, os.WriteFile(path, []byte("listen = 8080\nbogus = true\n"), 0o644))

	_, err := New().Read(context.Background(), path)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "line 2: bogus — allowed keys here:")
}
