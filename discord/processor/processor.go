package processor

import (
	"strings"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/types"
)

func Process(m *discordgo.MessageCreate) types.AgnosticEvent {
	if strings.HasPrefix(m.Content, "!mtd") {
		return commandCreate(m)
	}

	return messageCreate(m)
}

func messageCreate(m *discordgo.MessageCreate) types.MessageCreated {
	return types.MessageCreated{
		From: types.DiscordUser{
			Username:       m.Author.Username,
			ProfileIconURL: m.Author.AvatarURL("256"),
			Id:             m.Author.ID,
		},
		Content: m.Content,
		Channel: types.DiscordChannel{
			Id: m.ChannelID,
		},
	}
}

func commandCreate(m *discordgo.MessageCreate) types.Command {
	return types.Command{
		From: types.DiscordUser{
			Username:       m.Author.Username,
			ProfileIconURL: m.Author.AvatarURL("256"),
			Id:             m.Author.ID,
		},
		Args: strings.Split(m.Content, " "),
		Channel: types.DiscordChannel{
			Id: m.ChannelID,
		},
	}
}
