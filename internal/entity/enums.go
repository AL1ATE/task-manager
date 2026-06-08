package entity

type TaskStatus string

const (
	StatusTODO       TaskStatus = "TODO"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusReview     TaskStatus = "REVIEW"
	StatusToTest     TaskStatus = "TO_TEST"
	StatusInTest     TaskStatus = "IN_TEST"
	StatusDone       TaskStatus = "DONE"
)

func (s TaskStatus) IsValid() bool {
	switch s {
	case StatusTODO, StatusInProgress, StatusReview, StatusDone:
		return true
	}
	return false
}
