package entities

import "fmt"

type DomainError struct {
	message string
}

func newDomainError(message string) *DomainError {
	return &DomainError{message: message}
}

func (e *DomainError) Error() string {
	return e.message
}

var (
	ErrServiceNotFound      = newDomainError("service not found")
	ErrProtocolNotPublished = newDomainError("the service contract is not published yet")
	ErrEmptyProtocol        = newDomainError("the contract is empty")
	ErrInvalidProtocol      = newDomainError("the response does not look like an OpenAPI contract")
	ErrEmptyCommitRevision  = newDomainError("commit revision not specified")
	// Форма без образа не даст платформе сгенерировать манифесты — отказываем
	// до обращения к сети (DEP-02).
	ErrFormRequiresImage = newDomainError("a service file with a spec was found — specify the image address with the --image flag")

	ErrUnknownEnvironment = newDomainError("environment name — lowercase Latin letters, digits and hyphens, up to 32 characters, not default")
	// Секция [env.<имя>] в манифесте, имя которой окружением быть не может.
	ErrUnknownFormEnvironment = newDomainError("section [env.<environment>] in the service file: environment name — lowercase Latin letters, digits and hyphens, up to 32 characters; the shared section is default")

	ErrMethodsUnsupportedForFormat = newDomainError("narrowing to methods is not supported for a contract of this format — remove methods from this dependency")
	// Срез до атрибутов (PRT-29) пока умеет только OpenAPI.
	ErrAttributesUnsupportedForFormat = newDomainError("slicing down to attributes is not supported for a contract of this format — remove attributes from this dependency")

	ErrManifestNoDependencies   = newDomainError("the manifest declares no dependencies")
	ErrManifestDependencyNoName = newDomainError("a dependency in the manifest has no service name")

	ErrManifestNoService         = newDomainError("the manifest does not declare the current service: add a [service] section with the service name (name)")
	ErrManifestServiceNoName     = newDomainError("the [service] section of the manifest has no service name (name)")
	ErrManifestServiceNoContract = newDomainError("the manifest does not declare the service contract: add a [[protocols]] list or contract in [service]")

	// Перечень [[protocols]] (CLI-23).
	ErrManifestMixedContractForms = newDomainError("the contract is declared both in [service] and in [[protocols]] — keep only the [[protocols]] list")
	ErrManifestProtocolNoName     = newDomainError("a [[protocols]] entry has no protocol name (name)")
	// Сборка (builds publish) несёт ровно один контракт без имени — до
	// многопротокольной сборки катите такие сервисы через protocols publish.
	ErrBuildMultipleContracts = newDomainError("a build carries one contract: several [[protocols]] entries in a build are not supported yet")
	ErrBuildNamedContract     = newDomainError("a build carries a contract without a protocol name: a named [[protocols]] entry in a build is not supported yet")

	ErrNoSession      = newDomainError("not signed in — run `stapel auth login`")
	ErrSessionExpired = newDomainError("the sign-in has expired or was revoked — sign in again: `stapel auth login`")

	ErrCancelled           = newDomainError("cancelled — nothing was changed in the cluster")
	ErrEmptyClusterName    = newDomainError("specify the cluster name: --name")
	ErrNoKubeContext       = newDomainError("could not determine the cluster: kubeconfig has no active context")
	ErrClusterAccessDenied = newDomainError("your access is not enough to grant permissions to the platform — cluster administrator access is required")
	// Топология — заявление владельца (CLS-03).
	ErrUnknownClusterTopology = newDomainError("cluster topology must be one of: zonal, regional")

	// Установка оператора СУБД в подключённый кластер (DB-05).
	ErrEmptyEngine         = newDomainError("specify the database type: --engine")
	ErrUnknownEngine       = newDomainError("the platform does not support a database of this type")
	ErrClusterNotConnected = newDomainError("this cluster is not connected to the platform — run stapel clusters connect first")
	// Кластер назван явно (DB-10), но такого имени среди подключённых нет.
	ErrNamedClusterNotConnected = newDomainError("there is no cluster with this name among those connected to the platform")
	ErrOperatorInstallDenied    = newDomainError("your access is not enough to install the operator — cluster administrator access is required")
	ErrOperatorNotReady         = newDomainError("the operator is installed but did not come up in the allotted time — check its pods in the cluster")
	ErrOperatorManifestBroken   = newDomainError("the operator manifest received from the platform cannot be parsed")

	// Сборщик вывода сервисов в кластере приложений (TRA-559).
	ErrEmptyLogKey                   = newDomainError("specify the log ingestion key: --key-file or the STAPEL_LOGS_KEY variable")
	ErrLogCollectorInstallDenied     = newDomainError("your access is not enough to install the log collector — cluster administrator access is required")
	ErrLogCollectorNotReady          = newDomainError("the log collector is installed but did not come up in the allotted time — check the pods in namespace stapel-logs")
	ErrEmptyMetricsKey               = newDomainError("specify the metrics ingestion key: --key-file or the STAPEL_METRICS_KEY variable")
	ErrMetricsCollectorInstallDenied = newDomainError("your access is not enough to install the metrics collector — cluster administrator access is required")
	ErrMetricsCollectorNotReady      = newDomainError("the metrics collector is installed but did not come up in the allotted time — check the pods in namespace stapel-metrics")

	ErrLoginRequired = newDomainError("the platform requires sign-in: run `stapel auth login` or set an access token in STAPEL_API_TOKEN")
	ErrTokenRejected = newDomainError("the token from STAPEL_API_TOKEN was rejected by the platform — it is revoked, expired or wrong")
	// ErrCITokenRejected — токен запуска GitHub Actions (TRA-485) платформа не
	// приняла: репозиторий не привязан к сервису.
	ErrCITokenRejected = newDomainError("the GitHub Actions run token was rejected by the platform — the repository is not linked to a service on the platform; link it or set STAPEL_API_TOKEN")
	// Секрет прежнего вида (до IAP-04) платформа с IAP-05 не принимает: обменять
	// его на JWT нельзя, нужен перевыпуск.
	ErrLegacyToken = newDomainError("the legacy-format token in STAPEL_API_TOKEN is no longer accepted — reissue it in the platform UI (tokens section)")

	// Браузерный вход (IAP-03).
	ErrAuthorizationDenied  = newDomainError("the sign-in was not confirmed in the browser — nothing was saved")
	ErrAuthorizationTimeout = newDomainError("no response came from the browser — sign in again")
)

// UnsupportedProtocolFormatError сообщает, какой формат из манифеста CLI не
// поддерживает, и перечисляет поддерживаемые — чтобы опечатка не ушла на
// платформу публикацией не того типа.
type UnsupportedProtocolFormatError struct {
	Name string
}

func (e *UnsupportedProtocolFormatError) Error() string {
	return fmt.Sprintf("protocol format %q is not supported (supported: %s, %s)", e.Name, ProtocolFormatOpenAPI, ProtocolFormatGRPC)
}

// ManifestProtocolNoContractError — у записи [[protocols]] нет пути к контракту.
type ManifestProtocolNoContractError struct {
	Name string
}

func (e *ManifestProtocolNoContractError) Error() string {
	return fmt.Sprintf("[[protocols]] entry %q has no contract path (contract)", e.Name)
}

// ManifestDuplicateProtocolError — имя протокола объявлено в перечне повторно.
type ManifestDuplicateProtocolError struct {
	Name string
}

func (e *ManifestDuplicateProtocolError) Error() string {
	return fmt.Sprintf("protocol %q is declared in [[protocols]] more than once", e.Name)
}

// ServiceFileMissingError — в каталоге нет файла сервиса (TRA-556).
type ServiceFileMissingError struct {
	// Expected — имя файла, которое ожидалось.
	Expected string
	// Dir — каталог, где его искали.
	Dir string
}

func (e *ServiceFileMissingError) Error() string {
	return fmt.Sprintf("directory %s has no service file: %s is expected in the repository root (another path — with the --file flag)", e.Dir, e.Expected)
}

// OrganizationNotFoundError — названной организации нет среди организаций
// пользователя: её не существует или он в ней не участник (TRA-588).
type OrganizationNotFoundError struct {
	Name string
}

func (e *OrganizationNotFoundError) Error() string {
	return fmt.Sprintf("organization “%s” is not among yours — the choice is not changed; list: `stapel org list`", e.Name)
}
