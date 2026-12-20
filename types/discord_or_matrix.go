package types

type User interface{ isUser() }

type DiscordUser struct {
	Username       string
	ProfileIconURL string
	Id             string
}

type MatrixUser struct {
	MatrixId string
}

func (DiscordUser) isUser() {}
func (MatrixUser) isUser()  {}

type Channel interface{ isChannel() }

type DiscordChannel struct {
	Id string
}

type MatrixRoom struct {
	Id string
}

func (DiscordChannel) isChannel() {}
func (MatrixRoom) isChannel()     {}
