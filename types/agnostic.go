package types

type AgnosticEvent interface{ AgnosticEvent() }

type MessageCreated struct {
	From        User
	Content     string
	Channel     Channel
	Attachments []Attachment
}

type SelfMessage struct {
	Content string
	Channel Channel
}

type Command struct {
	From    User
	Args    []string
	Channel Channel
}

type DiscordDeleteWebhook struct {
	Id string
}

type Kill struct{}

func (MessageCreated) AgnosticEvent()       {}
func (SelfMessage) AgnosticEvent()          {}
func (Command) AgnosticEvent()              {}
func (DiscordDeleteWebhook) AgnosticEvent() {}
func (Kill) AgnosticEvent()                 {}

type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}
