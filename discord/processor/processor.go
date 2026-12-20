package processor

import (
	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/types"
)

func MessageCreate(m *discordgo.MessageCreate) types.MessageCreated {
	return types.MessageCreated{
		From: types.DiscordUser{
			Username:       m.Author.Username,
			ProfileIconURL: m.Author.Avatar,
			Id:             m.Author.ID,
		},
		Content: m.Content,
		Channel: types.DiscordChannel{
			Id: m.ChannelID,
		},
	}
}
