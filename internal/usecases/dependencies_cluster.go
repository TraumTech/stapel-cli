package usecases

// ClusterTarget — координаты кластера, взятые из локального доступа оператора.
type ClusterTarget struct {
	Endpoint      string
	CACertificate string
	// ContextName — какой контекст выбран; показывается перед применением.
	ContextName string
}
