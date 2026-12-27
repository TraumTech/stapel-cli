package entities

// AccessRule — правило доступа, которое платформа просит в кластере. Форма
// повторяет правило роли Kubernetes: команда строит из него объект и применяет,
// ничего не разбирая.
type AccessRule struct {
	APIGroups []string
	Resources []string
	Verbs     []string
	// Comment — зачем эти права; показывается перед применением.
	Comment string
}

// PlatformCluster — кластер платформы, каким его отдаёт платформа.
type PlatformCluster struct {
	ID        string
	Name      string
	Connected bool
}
