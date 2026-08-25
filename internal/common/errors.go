package common

type Code int

const (
	CodeOK                 Code = 0
	CodeBadParam           Code = 1001
	CodeNotLoggedIn        Code = 1002
	CodeSystemError        Code = 1003
	CodeAccountExists      Code = 2001
	CodeAccountOrPassWrong Code = 2002
	CodeRoomNotFound       Code = 3001
	CodeRoomState          Code = 3002
	CodeNotYourTurn        Code = 3003
	CodeAlreadyInMatch     Code = 3004
	CodeNotInRoom          Code = 3005
	CodeIllegalPlay        Code = 4001
	CodePlayNotBeatLast    Code = 4002
	CodeCardsNotOwned      Code = 4003
	CodeDBUnavailable      Code = 5001
	CodeRedisUnavailable   Code = 5002
)
