package entity

type Question struct {
	ID             uint
	Text           string
	PossibleAnswer []PossibleAnswer
	Difficulty     string
	CorrectAnswer  uint
	Category       uint
}

type PossibleAnswer struct {
	ID     uint
	Text   string
	Choice PossibleAnswerChoice
}

type PossibleAnswerChoice uint8

const (
	PossibleAnswerA PossibleAnswerChoice = iota + 1
	PossibleAnswerB
	PossibleAnswerC
	PossibleAnswerD
)

func (p PossibleAnswerChoice) IsValid() bool {
	if p >= PossibleAnswerA && p <= PossibleAnswerD {
		return true
	}
	return false
}

type DifficultyLevel uint8

const (
	Easy DifficultyLevel = iota + 1
	Medium
	Hard
)

func (d DifficultyLevel) IsValid() bool {
	if d >= Easy && d <= Hard {
		return true
	}
	return false
}
