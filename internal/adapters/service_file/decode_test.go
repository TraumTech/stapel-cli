package servicefile

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func unknownKeys(t *testing.T, source string) []UnknownKey {
	t.Helper()
	_, err := Decode("stapel.toml", []byte(source))
	var unknown *UnknownKeysError
	require.ErrorAs(t, err, &unknown)
	return unknown.Keys
}

// TRA-554/AC-1, AC-2: незнакомый ключ — ошибка с ключом, строкой и подсказкой.
func TestDecodeUnknownKeyNamesLineAndSuggestion(t *testing.T) {
	source := "replica = 2\n\nlisten = 8080\n"

	_, err := Decode("stapel.toml", []byte(source))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "line 1: replica — did you mean replicas")
	assert.Equal(t, []UnknownKey{
		{Line: 1, Key: "replica", Hint: "did you mean replicas"},
	}, unknownKeys(t, source))
}

// TRA-554/AC-3: незнакомая секция названа один раз, со своей строкой.
func TestDecodeUnknownSection(t *testing.T) {
	source := "[[variable]]\nA = \"1\"\nB = \"2\"\n"

	_, err := Decode("stapel.toml", []byte(source))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "line 1: section [variable] — did you mean variables")
	assert.Len(t, unknownKeys(t, source), 1)
}

// Массив процессов удалён из формата: файл с [[processes]] отклоняется как
// незнакомая секция (TRA-671/AC-1).
func TestDecodeRejectsProcessesSection(t *testing.T) {
	source := "[[processes]]\nname = \"server\"\nlisten = 8080\n"

	_, err := Decode("stapel.toml", []byte(source))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "section [processes]")
	keys := unknownKeys(t, source)
	require.Len(t, keys, 1)
	assert.True(t, keys[0].Section)
	assert.Equal(t, "processes", keys[0].Key)
}

// Секции окружений удалены из формата: файл с [env.*] отклоняется как незнакомая.
func TestDecodeRejectsEnvironmentSection(t *testing.T) {
	source := "listen = 8080\n\n[env.prod]\nreplicas = 2\n"

	_, err := Decode("stapel.toml", []byte(source))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "section [env.prod]")
}

// TRA-554/AC-4: перечислены все незнакомые ключи, по порядку строк.
func TestDecodeReportsEveryUnknownKey(t *testing.T) {
	keys := unknownKeys(t, `servise = "x"

lisen = 8080
bogus = true

[cors]
bogus = true

[[access]]
bogus = true

[left]
enabled = true
`)

	assert.Equal(t, []UnknownKey{
		{Line: 1, Key: "servise", Hint: "did you mean service"},
		{Line: 3, Key: "lisen", Hint: "did you mean listen"},
		{Line: 4, Key: "bogus", Hint: "allowed keys here: service, protocols, destination, dependencies, listen, command, cpu, memory, ports, streaming, access, cors, databases, buckets, variables, replicas"},
		{Line: 7, Key: "cors.bogus", Hint: "allowed keys here: origins, headers"},
		{Line: 10, Key: "access.bogus", Hint: "allowed keys here: paths, methods, sources, anonymous, passthrough"},
		{Line: 12, Key: "left", Section: true, Hint: "allowed keys here: service, protocols, destination, dependencies, listen, command, cpu, memory, ports, streaming, access, cors, databases, buckets, variables, replicas"},
	}, keys)
}

// Свободные имена — переменные, порты, имена баз — не ключи формата.
func TestDecodeAcceptsFreeNames(t *testing.T) {
	file, err := Decode("stapel.toml", []byte(`
replicas = 2
listen = 8080

[variables]
ANY_NAME = "v"

[service]
name = "svc"

[ports]
anything = 9000
`))

	require.NoError(t, err)
	assert.Equal(t, "svc", file.Service.Name)
	assert.Equal(t, 2, file.Replicas)
	assert.Equal(t, map[string]string{"ANY_NAME": "v"}, file.Variables)
	require.NotNil(t, file.Listen)
	assert.Equal(t, 8080, *file.Listen)
	assert.Equal(t, map[string]int{"anything": 9000}, file.Ports)
}

func TestDecodeWrongValueType(t *testing.T) {
	for source, want := range map[string]string{
		"listen = \"8080\"\n":   "stapel.toml: line 1: listen — expected an integer",
		"command = \"./app\"\n": "stapel.toml: line 1: command — expected a list of strings",
		"[variables]\nA = 1\n":  "stapel.toml: line 2: variables.A — expected a quoted string",
		"ports = 1\n":           "stapel.toml: line 1: ports — expected a section",
	} {
		_, err := Decode("stapel.toml", []byte(source))
		assert.EqualError(t, err, want)
	}
}

func TestDecodeBrokenSyntaxNamesLine(t *testing.T) {
	_, err := Decode("stapel.toml", []byte("[service]\nname = \"a\"\n[cors\n"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "stapel.toml is not valid TOML: line 3")
}

// Файл самого репозитория — действующий пример формата.
func TestDecodeOwnServiceFile(t *testing.T) {
	data, err := os.ReadFile("../../../stapel.toml")
	require.NoError(t, err)

	_, err = Decode("paas.toml", data)

	assert.NoError(t, err)
}
