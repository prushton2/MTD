package processor

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/types"
)

func ProcessCreate(m *discordgo.MessageCreate, s *discordgo.Session, db *sql.DB) types.AgnosticEvent {
	if strings.HasPrefix(m.Content, "!mtd") {
		return commandCreate(m, s)
	}

	var bridge_id string
	err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", m.ChannelID).Scan(&bridge_id)
	if errors.Is(err, sql.ErrNoRows) {
		return types.NilEvent{}
	} else if err != nil {
		fmt.Println(err)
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
	if m.Type == discordgo.MessageTypeReply && m.ReferencedMessage != nil {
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
			IsAdmin:        false,
		},
		Content:     m.Content,
		Reply:       reply,
		Attachments: attachments,
		Channel: types.DiscordChannel{
			Id: m.ChannelID,
		},
	}
}

func commandCreate(m *discordgo.MessageCreate, s *discordgo.Session) types.Command {
	perms, err := s.UserChannelPermissions(m.Author.ID, m.ChannelID)
	isAdmin := err == nil && perms&discordgo.PermissionAdministrator != 0

	return types.Command{
		From: types.DiscordUser{
			Username:       m.Author.Username,
			ProfileIconURL: m.Author.AvatarURL("256"),
			Id:             m.Author.ID,
			IsAdmin:        isAdmin,
		},
		Args: strings.Split(m.Content, " "),
		Channel: types.DiscordChannel{
			Id: m.ChannelID,
		},
	}
}

func ProcessEdit(m *discordgo.MessageUpdate, s *discordgo.Session, db *sql.DB) types.AgnosticEvent {
	var bridge_id string
	err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", m.ChannelID).Scan(&bridge_id)
	if errors.Is(err, sql.ErrNoRows) {
		return types.NilEvent{}
	} else if err != nil {
		fmt.Println(err)
		return types.NilEvent{}
	}

	return types.Edit{
		EventToEdit: types.Event{
			EventId: m.ID,
		},
		NewContent: m.Content,
	}
}
