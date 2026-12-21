package types

type AgnosticEvent interface{ AgnosticEvent() }

type MessageCreated struct {
	From    User
	Content string
	Channel Channel
}

type Command struct {
	From    User
	Args    []string
	Channel Channel
}

func (MessageCreated) AgnosticEvent() {}
func (Command) AgnosticEvent()        {}

type Kill struct{}

func (Kill) AgnosticEvent() {}
