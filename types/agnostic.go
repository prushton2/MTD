package types

type AgnosticEvent interface{ AgnosticEvent() }

type Message struct {
	Event       Event
	From        User
	Content     string
	Reply       *Reply
	Channel     Channel
	Attachments []Attachment
}

type Edit struct {
	EventToEdit Event
	NewContent  string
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

type NilEvent struct{}

type Kill struct{}

func (Message) AgnosticEvent()              {}
func (Edit) AgnosticEvent()                 {}
func (SelfMessage) AgnosticEvent()          {}
func (Command) AgnosticEvent()              {}
func (DiscordDeleteWebhook) AgnosticEvent() {}
func (Kill) AgnosticEvent()                 {}
func (NilEvent) AgnosticEvent()             {}

type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

type Reply struct {
	EventId         string
	FallbackContent string
	FallbackSender  string
}

type Event struct {
	EventId  string
	BridgeId string
}
