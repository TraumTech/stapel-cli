package entities

// DefaultMetricsPushURL — адрес приёма метрик платформы.
const DefaultMetricsPushURL = "https://metrics.stapel.sh/api/v1/write"

// MetricsCollector — сборщик метрик сервисов в кластере приложений (TRA-605):
// опрашивает порт metrics подов, выкаченных платформой, и шлёт платформе. Чей
// это кластер, платформа узнаёт по ключу.
type MetricsCollector struct {
	PushURL string
	Key     string
	// Shared — кластер общий: метрики пода уходят в раздел организации из его
	// меток, поды без этих меток не опрашиваются.
	Shared bool
}
