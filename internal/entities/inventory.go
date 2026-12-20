package entities

import (
	"fmt"
	"slices"
	"sort"
)

// PlatformUIURL — интерфейс платформы: туда ведут подсказки «где завести».
const PlatformUIURL = "https://stapel.sh"

// Inventory — что заведено в организации из того, на что ссылается файл
// сервиса: окружения, доменные зоны, СУБД и хранилища (TRA-556).
type Inventory struct {
	Environments []string
	Zones        []string
	Servers      []string
}

// MissingReference — файл сервиса ссылается на то, чего в организации нет.
type MissingReference struct {
	// What — чего нет: «окружение staging».
	What string
	// Where — где в файле на это ссылаются: «секция [env.staging]».
	Where string
	// Remedy — где это завести.
	Remedy string
}

func (m MissingReference) String() string {
	return fmt.Sprintf("%s (%s) — not found in the organization; %s", m.What, m.Where, m.Remedy)
}

// MissingReferences сверяет ссылки формы с заведённым в организации. Порядок —
// как в файле: окружения, зоны процессов, СУБД баз, хранилища бакетов.
func (d *FormDeclaration) MissingReferences(inventory Inventory) []MissingReference {
	var missing []MissingReference

	environments := make([]string, 0, len(d.Environments))
	for name := range d.Environments {
		if name != DefaultEnvironmentKey {
			environments = append(environments, name)
		}
	}
	sort.Strings(environments)
	for _, name := range environments {
		if !slices.Contains(inventory.Environments, name) {
			missing = append(missing, MissingReference{
				What:   "environment " + name,
				Where:  fmt.Sprintf("section [env.%s]", name),
				Remedy: "environments are created at " + PlatformUIURL + "/clusters",
			})
		}
	}

	zone := func(name, where string) {
		if name == "" || slices.Contains(inventory.Zones, name) {
			return
		}
		missing = append(missing, MissingReference{
			What:   "domain zone " + name,
			Where:  where,
			Remedy: "zones are created at " + PlatformUIURL + "/domains",
		})
	}
	for _, p := range d.Processes {
		zone(p.Zone, fmt.Sprintf("zone of process %q", p.Name))
		for _, a := range p.Aliases {
			zone(a.Zone, fmt.Sprintf("zone in aliases of process %q", p.Name))
		}
		for _, r := range p.Routes {
			zone(r.Zone, fmt.Sprintf("zone of port entry %q of process %q", r.Port, p.Name))
			for _, a := range r.Aliases {
				zone(a.Zone, fmt.Sprintf("zone in aliases of port entry %q of process %q", r.Port, p.Name))
			}
		}
	}

	server := func(name, where string) {
		if name == "" || slices.Contains(inventory.Servers, name) {
			return
		}
		missing = append(missing, MissingReference{
			What:   "database server or storage " + name,
			Where:  where,
			Remedy: "database servers and storages are connected at " + PlatformUIURL + "/databases",
		})
	}
	for _, db := range d.Databases {
		server(db.Server, fmt.Sprintf("server of database %q", db.Name))
	}
	for _, b := range d.Buckets {
		server(b.Server, fmt.Sprintf("server of bucket %q", b.Name))
	}
	for _, environment := range append([]string{DefaultEnvironmentKey}, environments...) {
		values := d.Environments[environment]
		for _, name := range sortedKeys(values.Databases) {
			server(values.Databases[name].Server, fmt.Sprintf("server in [env.%s.databases.%s]", environment, name))
		}
		for _, name := range sortedKeys(values.Buckets) {
			server(values.Buckets[name].Server, fmt.Sprintf("server in [env.%s.buckets.%s]", environment, name))
		}
	}
	return missing
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
