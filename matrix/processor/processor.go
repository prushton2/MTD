package processor

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"prushton.com/mtd/types"
	"prushton.com/mtd/utils"
)

func Process(m *event.Event, as *appservice.AppService, db *sql.DB) types.AgnosticEvent {
	// Ensure body is parseable
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	public_avatar_url, err := CacheMatrixAvatar(as.BotClient(), db, m.Sender)
	if err != nil {
		fmt.Printf("Could not get avatar url %s\n", err)
	}

	if strings.HasPrefix(content.Body, "!mtd") {
		return commandCreate(m, public_avatar_url)
	}

	return messageCreate(m, public_avatar_url, as.BotClient())
}

func messageCreate(m *event.Event, avatar_url string, cli *mautrix.Client) types.Message {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	attachments := make([]types.Attachment, 0)
	msg := m.Content.AsMessage()
	if msg.MsgType.IsMedia() {
		data, err := utils.DownloadMxcUrl(string(msg.URL), cli)
		if err != nil {
			fmt.Printf("Error saving image: %s\n", err)
		}
		attachments = append(attachments, types.Attachment{
			Filename:    msg.FileName,
			ContentType: msg.Info.MimeType,
			Data:        data,
		})
	}

	var reply *types.Reply = nil

	if replyID := msg.RelatesTo.GetNonFallbackReplyTo(); replyID != "" {
		reply = &types.Reply{
			EventId: replyID.String(),
		}
	}

	return types.Message{
		Event: types.Event{
			EventId: string(m.ID),
		},
		From: types.MatrixUser{
			MatrixId:        m.Sender.String(),
			DisplayName:     m.Sender.Localpart(),
			PublicAvatarUrl: avatar_url,
		},
		Content:     content.Body,
		Reply:       reply,
		Attachments: attachments,
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}

func commandCreate(m *event.Event, avatar_url string) types.Command {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	return types.Command{
		From: types.MatrixUser{
			MatrixId:        m.Sender.String(),
			DisplayName:     m.Sender.Localpart(),
			PublicAvatarUrl: avatar_url,
		},
		Args: strings.Split(content.Body, " "),
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}
