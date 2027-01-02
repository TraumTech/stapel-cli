// Package servicefile — транспортная форма файла сервиса и его строгий
// разбор: незнакомый ключ — ошибка с номером строки и подсказкой, а не
// молчаливый пропуск (TRA-554).
package servicefile

// File — весь файл сервиса: манифест и форма читаются из одного файла, поэтому
// допустимые ключи описаны одной структурой.
type File struct {
	Service      *Service     `toml:"service"`
	Protocols    []Protocol   `toml:"protocols"`
	Destination  string       `toml:"destination"`
	Dependencies []Dependency `toml:"dependencies"`

	// Единственный безымянный процесс: его поля лежат на верхнем уровне.
	// Listen — порт, который слушает процесс; nil — ключ не объявлен (воркер).
	Listen    *int           `toml:"listen"`
	Command   []string       `toml:"command"`
	CPU       string         `toml:"cpu"`
	Memory    string         `toml:"memory"`
	Ports     map[string]int `toml:"ports"`
	Streaming bool           `toml:"streaming"`
	Access    []Access       `toml:"access"`
	CORS      CORS           `toml:"cors"`
	// Databases — потребности в базах (DB-03): [[databases]].
	Databases []Database `toml:"databases"`
	// Buckets — потребности в бакетах (OBJ-06): [[buckets]].
	Buckets []Bucket `toml:"buckets"`
	// Variables — переменные, объявленные в манифесте: [variables].
	Variables map[string]string `toml:"variables"`
	// Replicas — число реплик, объявленное в манифесте; 0 — не задано.
	Replicas int `toml:"replicas"`
}

type Service struct {
	Name     string `toml:"name"`
	Contract string `toml:"contract"`
	Format   string `toml:"format"`
}

type Protocol struct {
	Name     string `toml:"name"`
	Contract string `toml:"contract"`
	Format   string `toml:"format"`
}

type Dependency struct {
	Name       string   `toml:"name"`
	Methods    []string `toml:"methods"`
	Waived     []string `toml:"waived"`
	Attributes []string `toml:"attributes"`
}

type Bucket struct {
	Name   string `toml:"name"`
	Server string `toml:"server"`
	Size   string `toml:"size"`
}

type Database struct {
	Name   string `toml:"name"`
	Engine string `toml:"engine"`
	// server — прежний способ назвать подключённую СУБД владельца; пусто —
	// своя СУБД сервиса, её заводит платформа.
	Server string `toml:"server"`
	// variable — переменная с доступом; пусто — умолчание платформы из имени.
	Variable string `toml:"variable"`
}

type CORS struct {
	Origins []string `toml:"origins"`
	Headers []string `toml:"headers"`
}

type Access struct {
	Paths     []string `toml:"paths"`
	Methods   []string `toml:"methods"`
	Sources   []string `toml:"sources"`
	Anonymous bool     `toml:"anonymous"`
	// passthrough — вход проверяет сам процесс (TRA-521).
	Passthrough bool `toml:"passthrough"`
}

// HasForm — объявлена ли форма сервиса: любое поле процесса или объявленные
// значения формы. Файл только с [service] и зависимостями — «формы нет».
func (f *File) HasForm() bool {
	return f.Listen != nil || len(f.Command) > 0 || f.CPU != "" || f.Memory != "" ||
		len(f.Ports) > 0 || f.Streaming || len(f.Access) > 0 ||
		len(f.CORS.Origins) > 0 || len(f.CORS.Headers) > 0 ||
		len(f.Variables) > 0 || f.Replicas != 0 || len(f.Databases) > 0 || len(f.Buckets) > 0
}
