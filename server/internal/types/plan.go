package types //nolint:revive,nolintlint // the package name Flexprice uses for shared values; whichever file the linter lists first carries the report

type Plan string

const (
	PlanFree Plan = "free"
	PlanPaid Plan = "paid"
)
