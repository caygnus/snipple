package types //nolint:revive,nolintlint // the package name for shared values; whichever file the linter lists first carries the report

type Plan string

const (
	PlanFree Plan = "free"
	PlanPaid Plan = "paid"
)
