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
	source := "replica = 2\n\n[[processes]]\nname = \"server\"\n"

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

// Секции окружений удалены из формата: файл с [env.*] отклоняется как незнакомый.
func TestDecodeRejectsEnvironmentSection(t *testing.T) {
	source := "[[processes]]\nname = \"server\"\n\n[env.prod]\nreplicas = 2\n"

	_, err := Decode("stapel.toml", []byte(source))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "section [env.prod]")
}

// TRA-554/AC-4: перечислены все незнакомые ключи, по порядку строк.
func TestDecodeReportsEveryUnknownKey(t *testing.T) {
	keys := unknownKeys(t, `servise = "x"

[[processes]]
lisen = 8080
replicas = 2
bogus = true

[[processes.routes]]
prot = "admin"

[metrics]
enabled = true
`)

	assert.Equal(t, []UnknownKey{
		{Line: 1, Key: "servise", Hint: "did you mean service"},
		{Line: 4, Key: "processes.lisen", Hint: "did you mean listen"},
		{Line: 5, Key: "processes.replicas", Hint: "key replicas is set in the file root"},
		{Line: 6, Key: "processes.bogus", Hint: "allowed keys here: name, listen, command, cpu, memory, ports, streaming, access, cors"},
		{Line: 8, Key: "processes.routes", Section: true, Hint: "allowed keys here: name, listen, command, cpu, memory, ports, streaming, access, cors"},
		{Line: 11, Key: "metrics", Section: true, Hint: "allowed keys here: service, protocols, destination, dependencies, processes, databases, buckets, variables, replicas"},
	}, keys)
}

// Свободные имена — переменные, порты, имена баз — не ключи формата.
func TestDecodeAcceptsFreeNames(t *testing.T) {
	file, err := Decode("stapel.toml", []byte(`
replicas = 2

[variables]
ANY_NAME = "v"

[service]
name = "svc"

[[processes]]
name = "server"
listen = 8080

[processes.ports]
anything = 9000
`))

	require.NoError(t, err)
	assert.Equal(t, "svc", file.Service.Name)
	assert.Equal(t, 2, file.Replicas)
	assert.Equal(t, map[string]string{"ANY_NAME": "v"}, file.Variables)
	assert.Equal(t, map[string]int{"anything": 9000}, file.Processes[0].Ports)
}

func TestDecodeWrongValueType(t *testing.T) {
	for source, want := range map[string]string{
		"[[processes]]\nlisten = \"8080\"\n":   "stapel.toml: line 2: processes.listen — expected an integer",
		"[[processes]]\ncommand = \"./app\"\n": "stapel.toml: line 2: processes.command — expected a list of strings",
		"[variables]\nA = 1\n":                 "stapel.toml: line 2: variables.A — expected a quoted string",
		"processes = 1\n":                      "stapel.toml: line 1: processes — expected a list of sections [[...]]",
	} {
		_, err := Decode("stapel.toml", []byte(source))
		assert.EqualError(t, err, want)
	}
}

func TestDecodeBrokenSyntaxNamesLine(t *testing.T) {
	_, err := Decode("stapel.toml", []byte("[service]\nname = \"a\"\n[[processes\n"))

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
