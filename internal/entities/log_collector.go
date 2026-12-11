package entities

// DefaultLogPushURL — адрес приёма логов платформы.
// Протокол Loki; строка хранится как есть, метки стрима — низкокардинальные.
const DefaultLogPushURL = "https://logs.stapel.sh/insert/loki/api/v1/push?_stream_fields=namespace,app,container&disable_message_parsing=1"

// LogCollector — сборщик вывода сервисов в кластере приложений (TRA-559):
// читает вывод подов на нодах и шлёт платформе. Чей это кластер, платформа
// узнаёт по ключу, поэтому id кластера сборщику не нужен.
type LogCollector struct {
	PushURL string
	Key     string
	// Shared — кластер общий: вывод пода уходит в раздел организации из его
	// меток, вывод подов без этих меток не собирается.
	Shared bool
}
