package entities

// ManifestObject — один объект манифеста; показывается до применения.
type ManifestObject struct {
	Kind      string
	Namespace string
	Name      string
}

// ObjectChange — что стало с объектом после применения.
type ObjectChange struct {
	ManifestObject
	Change Change
}

type Change string

const (
	ChangeCreated   Change = "created"
	ChangeUpdated   Change = "updated"
	ChangeUnchanged Change = "unchanged"
)

// OperatorInstallReport — итог установки: по объектам, чтобы повтор честно
// говорил «менять нечего», а обновление — что именно обновилось.
type OperatorInstallReport struct {
	Changes []ObjectChange
}

func (r OperatorInstallReport) Count(change Change) int {
	n := 0
	for _, c := range r.Changes {
		if c.Change == change {
			n++
		}
	}
	return n
}
