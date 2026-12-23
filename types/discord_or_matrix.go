package types

type User interface{ isUser() }

type DiscordUser struct {
	Username       string
	ProfileIconURL string
	Id             string
	IsAdmin        bool
}

type MatrixUser struct {
	MatrixId        string
	DisplayName     string
	PublicAvatarUrl string
	PowerLevel      int
}

type DiscordGhost struct {
	Username       string
	ProfileIconURL string
}

func (DiscordUser) isUser()  {}
func (MatrixUser) isUser()   {}
func (DiscordGhost) isUser() {}

type Channel interface{ isChannel() }

type DiscordChannel struct {
	Id string
}

type MatrixRoom struct {
	Id string
}

func (DiscordChannel) isChannel() {}
func (MatrixRoom) isChannel()     {}
