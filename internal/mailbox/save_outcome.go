package mailbox

type SaveOutcome int

const (
	SaveOutcomeAliasMissing SaveOutcome = iota
	SaveOutcomeSaved
	SaveOutcomeDuplicate
)
