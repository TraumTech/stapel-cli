package entities

import (
	_ "embed"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	DockerfileName    = "Dockerfile"
	ServiceFileName   = "stapel.toml"
	DefaultListenPort = 8080

	githubHost         = "github.com"
	providerGitHub     = "github"
	githubPipelinePath = ".github/workflows/stapel.yml"

	connectionsURL = PlatformUIURL + "/connections"
)

// Конвейер — тот же, что платформа кладёт в репозиторий сама (paas-repositories,
// заготовка setup): правим там — переносим сюда.
//
//go:embed setup/github.yml
var githubPipeline string

var (
	ErrNotGitRepository   = newDomainError("there is no git repository here — run the command in the directory of your repository")
	ErrNoRepositoryRemote = newDomainError("the repository has no hosting address (remote origin) — the platform connects GitHub repositories")
	ErrDockerfileMissing  = newDomainError("there is no Dockerfile in the repository root — the platform builds the service from it; add a Dockerfile and try again. Nothing was created")
	ErrInvalidServiceName = newDomainError("service name — lowercase Latin letters, digits and hyphens (for example shop-backend); set it with the --name flag")
	ErrInvalidListenPort  = newDomainError("service port — a number from 1 to 65535")
	ErrInitCancelled      = newDomainError("cancelled — nothing was created")
)

// RepositoryRemote — где репозиторий рабочей копии лежит на хостинге.
type RepositoryRemote struct {
	Host string
	// FullName — «владелец/имя».
	FullName string
}

var scpRemoteRe = regexp.MustCompile(`^(?:[^@/]+@)?([^:/]+):(.+)$`)

// ParseRepositoryRemote разбирает адрес origin: https, ssh:// и git@host:path.
func ParseRepositoryRemote(raw string) (RepositoryRemote, error) {
	raw = strings.TrimSpace(raw)
	var host, path string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return RepositoryRemote{}, ErrNoRepositoryRemote
		}
		host, path = u.Hostname(), u.Path
	} else if m := scpRemoteRe.FindStringSubmatch(raw); m != nil {
		host, path = m[1], m[2]
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || !strings.Contains(path, "/") {
		return RepositoryRemote{}, ErrNoRepositoryRemote
	}
	return RepositoryRemote{Host: strings.ToLower(host), FullName: path}, nil
}

func (r RepositoryRemote) String() string { return r.Host + "/" + r.FullName }

// Name — имя репозитория без владельца.
func (r RepositoryRemote) Name() string {
	return r.FullName[strings.LastIndex(r.FullName, "/")+1:]
}

func (r RepositoryRemote) owner() string {
	return r.FullName[:strings.LastIndex(r.FullName, "/")]
}

func (r RepositoryRemote) onGitHub() bool { return r.Host == githubHost }

// HostedRepository — репозиторий, видимый платформе через подключения организации.
type HostedRepository struct {
	FullName string
	URL      string
	// Attached — уже привязан к сервису организации.
	Attached bool
}

func (h HostedRepository) Is(remote RepositoryRemote) bool {
	u, err := url.Parse(h.URL)
	return err == nil && strings.EqualFold(u.Hostname(), remote.Host) && strings.EqualFold(h.FullName, remote.FullName)
}

// HostingConnection — подключение организации к хостингу кода.
type HostingConnection struct {
	Provider     string
	AccountLogin string
}

func (c HostingConnection) owns(remote RepositoryRemote) bool {
	return c.Provider == providerGitHub && remote.onGitHub() && strings.EqualFold(remote.owner(), c.AccountLogin)
}

// RepositoryNotVisibleError — платформа не видит репозиторий рабочей копии
// (TRA-586/AC-6): называет, что подключить, и где.
type RepositoryNotVisibleError struct {
	Remote RepositoryRemote
	// AccountConnected — владелец репозитория подключён, но сам репозиторий
	// подключению не виден.
	AccountConnected bool
}

func (e *RepositoryNotVisibleError) Error() string {
	owner := e.Remote.Host + "/" + e.Remote.owner()
	switch {
	case e.AccountConnected:
		return fmt.Sprintf("the platform cannot see repository %s: account %s is connected, but the Stapel app has no access to this repository. Add the repository in the app settings on GitHub — the link is on the connections page: %s",
			e.Remote, owner, connectionsURL)
	case e.Remote.onGitHub():
		return fmt.Sprintf("repository %s is in a GitHub account that is not connected to the organization. Connect %s (install the Stapel app and grant access to the repository): %s",
			e.Remote, owner, connectionsURL)
	default:
		return fmt.Sprintf("repository %s is on a hosting the platform does not work with: it connects GitHub repositories", e.Remote)
	}
}

// NewRepositoryNotVisibleError выясняет по подключениям организации, чего не хватает.
func NewRepositoryNotVisibleError(remote RepositoryRemote, connections []HostingConnection) *RepositoryNotVisibleError {
	e := &RepositoryNotVisibleError{Remote: remote}
	for _, c := range connections {
		if c.owns(remote) {
			e.AccountConnected = true
		}
	}
	return e
}

var (
	exposeRe      = regexp.MustCompile(`(?im)^[ \t]*EXPOSE[ \t]+(\d+)`)
	serviceNameRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// DockerfileListenPort — последний EXPOSE (в многоэтапной сборке он относится
// к итоговому образу); found=false — EXPOSE нет, берётся порт по умолчанию.
func DockerfileListenPort(dockerfile string) (port int, found bool) {
	matches := exposeRe.FindAllStringSubmatch(dockerfile, -1)
	if len(matches) == 0 {
		return DefaultListenPort, false
	}
	port, err := strconv.Atoi(matches[len(matches)-1][1])
	if err != nil || port < 1 || port > 65535 {
		return DefaultListenPort, false
	}
	return port, true
}

func ValidateServiceName(name string) error {
	if !serviceNameRe.MatchString(name) {
		return ErrInvalidServiceName
	}
	return nil
}

// ServiceNameFromRepository — имя сервиса по умолчанию: имя репозитория,
// приведённое к правилам имён (My_App → my-app).
func ServiceNameFromRepository(repository string) string {
	name := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(repository), "-")
	return strings.Trim(name, "-")
}

// SetupFile — файл, который init кладёт в рабочую копию; Path — от корня репозитория.
type SetupFile struct {
	Path    string
	Purpose string
	Content string
}

func NewServiceFile(service string, port int) SetupFile {
	return SetupFile{
		Path:    ServiceFileName,
		Purpose: "service file",
		Content: fmt.Sprintf(`# stapel.toml — the service file for the platform: the name the service is registered under and
# what it listens on. The platform takes the start command from the image (ENTRYPOINT and CMD
# of the Dockerfile); the command field is only needed when several processes are started
# from one image.
[service]
name = %q

[[processes]]
name = %q
listen = %d
`, service, service, port),
	}
}

// NewPipelineFile — конвейер сборки: собирает образ из Dockerfile и публикует
// сборку на платформе.
func NewPipelineFile() SetupFile {
	return SetupFile{Path: githubPipelinePath, Purpose: "build in GitHub Actions", Content: githubPipeline}
}

var ErrServiceNameTaken = newDomainError("a service with this name already exists in the organization — set another name with the --name flag. Nothing was created")

// RegisteredService — сервис, заведённый командой init.
type RegisteredService struct {
	ID   string
	Name string
}

// URL — страница сервиса в интерфейсе платформы.
func (s RegisteredService) URL() string { return PlatformUIURL + "/services/" + s.ID }
