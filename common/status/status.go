package status

const (
	StatusInit   Status = "Init"
	StatusClosed Status = "Closed"
	StatusDown   Status = "Down"
	StatusUp     Status = "Up"
)


type Status string

func (ls Status) IsDown() (s bool) {
	if ls != StatusUp {
		s = true
	}
	return s
}

func (ls Status) IsUp() (s bool) {
	if ls == StatusUp {
		s = true
	}
	return s
}

func (ls Status) String() (s string) {
	return string(ls)
}