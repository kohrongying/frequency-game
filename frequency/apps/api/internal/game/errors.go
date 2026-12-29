package game

import "errors"

var (
	ErrStalePhase    = errors.New("the game has moved on")
	ErrWrongPhase    = errors.New("not possible in this phase")
	ErrNotHost       = errors.New("only the host can do that")
	ErrNotPlayer     = errors.New("not a player in this game")
	ErrIsAuthor      = errors.New("the author cannot guess")
	ErrTooEarly      = errors.New("time is not up yet")
	ErrTooLate       = errors.New("time is up")
	ErrRoomFull      = errors.New("the room is full")
	ErrBadName       = errors.New("names must be 1 to 20 characters")
	ErrBadSettings   = errors.New("unsupported timer setting")
	ErrAlreadySent   = errors.New("the category cannot change once an answer is sent")
	ErrAnswerEmpty   = errors.New("write an answer first")
	ErrAnswerNumber  = errors.New("answers cannot contain numbers")
	ErrAnswerEndWord = errors.New("answers cannot use either end word")
)
