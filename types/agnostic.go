package types

type AgnosticEvent interface{ AgnosticEvent() }

type MessageCreated struct {
	From    User
	Content string
	Channel Channel
}

func (MessageCreated) AgnosticEvent() {}

type Kill struct{}

func (Kill) AgnosticEvent() {}
