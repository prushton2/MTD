package processor

import (
	"io"
	"log"
	"net/http"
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

func messageCreate(m *discordgo.MessageCreate) types.Message {

	var attachments []types.Attachment = make([]types.Attachment, 0)
	for i := range m.Attachments {
		attachment := m.Attachments[i]

		resp, err := http.Get(attachment.URL)
		if err != nil {
			log.Printf("download attachment %s: %v", attachment.URL, err)
			continue
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			log.Printf("download attachment %s: status %s, err %v", attachment.URL, resp.Status, err)
			continue
		}

		attachments = append(attachments, types.Attachment{
			Filename:    attachment.Filename,
			ContentType: attachment.ContentType,
			Data:        data,
		})
	}

	var reply *types.Reply = nil
	if m.Type == 19 {
		reply = &types.Reply{
			EventId:         m.ReferencedMessage.ID,
			FallbackContent: m.ReferencedMessage.Content,
			FallbackSender:  m.ReferencedMessage.Author.Username,
		}
	}

	return types.Message{
		Event: types.Event{
			EventId: m.Message.ID,
		},
		From: types.DiscordUser{
			Username:       m.Author.Username,
			ProfileIconURL: m.Author.AvatarURL("256"),
			Id:             m.Author.ID,
		},
		Content:     m.Content,
		Reply:       reply,
		Attachments: attachments,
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
