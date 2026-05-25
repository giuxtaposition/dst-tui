package systemd

type Status int

const (
	StatusUnknown Status = iota
	StatusActive
	StatusInactive
	StatusFailed
)

func (s Status) String() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusInactive:
		return "inactive"
	case StatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

type Service struct {
	Name   string
	Status Status
	Sub    string // e.g. "running", "dead", "exited"
}

type StatusChecker interface {
	Check(name string) (Service, error)
}
