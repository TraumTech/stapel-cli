package entities

import (
	"fmt"
	"slices"
)

// PlatformUIURL — интерфейс платформы: туда ведут подсказки «где завести».
const PlatformUIURL = "https://stapel.sh"

// Inventory — что заведено на платформе из того, на что ссылается файл
// сервиса: СУБД и хранилища (TRA-556).
type Inventory struct {
	Servers []string
}

// MissingReference — файл сервиса ссылается на то, чего на платформе нет.
type MissingReference struct {
	// What — чего нет: «database server main».
	What string
	// Where — где в файле на это ссылаются: «zone of process "web"».
	Where string
	// Remedy — где это завести.
	Remedy string
}

func (m MissingReference) String() string {
	return fmt.Sprintf("%s (%s) — not found on the platform; %s", m.What, m.Where, m.Remedy)
}

// MissingReferences сверяет ссылки формы с заведённым на платформе. Порядок —
// как в файле: зоны процессов, СУБД баз, хранилища бакетов.
func (d *FormDeclaration) MissingReferences(inventory Inventory) []MissingReference {
	var missing []MissingReference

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
