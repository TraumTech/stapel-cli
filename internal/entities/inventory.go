package entities

import (
	"fmt"
	"slices"
)

// PlatformUIURL — интерфейс платформы: туда ведут подсказки «где завести».
const PlatformUIURL = "https://stapel.sh"

// Inventory — что заведено в организации из того, на что ссылается файл
// сервиса: доменные зоны, СУБД и хранилища (TRA-556).
type Inventory struct {
	Zones   []string
	Servers []string
}

// MissingReference — файл сервиса ссылается на то, чего в организации нет.
type MissingReference struct {
	// What — чего нет: «domain zone main».
	What string
	// Where — где в файле на это ссылаются: «zone of process "web"».
	Where string
	// Remedy — где это завести.
	Remedy string
}

func (m MissingReference) String() string {
	return fmt.Sprintf("%s (%s) — not found in the organization; %s", m.What, m.Where, m.Remedy)
}

// MissingReferences сверяет ссылки формы с заведённым в организации. Порядок —
// как в файле: зоны процессов, СУБД баз, хранилища бакетов.
func (d *FormDeclaration) MissingReferences(inventory Inventory) []MissingReference {
	var missing []MissingReference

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
	return missing
}
