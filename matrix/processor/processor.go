package processor

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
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

	if strings.HasPrefix(content.Body, "!mtd") {
		public_avatar_url, err := CacheMatrixAvatar(as.BotClient(), db, m.Sender)
		if err != nil {
			fmt.Printf("Could not get avatar url %s\n", err)
		}
		return commandCreate(m, public_avatar_url, as)
	}

	var bridge_id string
	err := db.QueryRow("SELECT id FROM bridges WHERE matrix_room_id = $1 AND approved = 1", string(m.RoomID)).Scan(&bridge_id)
	if errors.Is(err, sql.ErrNoRows) {
		return types.NilEvent{}
	} else if err != nil {
		fmt.Println(err)
	}

	public_avatar_url, err := CacheMatrixAvatar(as.BotClient(), db, m.Sender)
	if err != nil {
		fmt.Printf("Could not get avatar url %s\n", err)
	}

	if originalID := m.Content.AsMessage().RelatesTo.GetReplaceID(); originalID != "" {
		return editCreate(m, originalID, as.BotClient())
	}

	return messageCreate(m, public_avatar_url, as.BotClient())
}

func messageCreate(m *event.Event, avatar_url string, cli *mautrix.Client) types.AgnosticEvent {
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
		} else {
			mimeType := "application/octet-stream"
			if msg.Info != nil && msg.Info.MimeType != "" {
				mimeType = msg.Info.MimeType
			}

			attachments = append(attachments, types.Attachment{
				Filename:    msg.FileName,
				ContentType: mimeType,
				Data:        data,
			})
		}
	}

	var reply *types.Reply = nil

	if replyID := msg.RelatesTo.GetNonFallbackReplyTo(); replyID != "" {
		fallback := fetchReply(m.RoomID, replyID, cli)
		if fallback == nil {
			fallback = &types.Reply{
				FallbackContent: "Original Message Could Not Be Loaded",
				FallbackSender:  "",
			}
		}
		content.Body = event.TrimReplyFallbackText(content.Body)

		reply = &types.Reply{
			EventId:         replyID.String(),
			FallbackContent: fallback.FallbackContent,
			FallbackSender:  fallback.FallbackSender,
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

func editCreate(m *event.Event, originalID id.EventID, cli *mautrix.Client) types.AgnosticEvent {
	// Only the original sender may edit, and the original must be in this room
	original, err := cli.GetEvent(context.Background(), m.RoomID, originalID)
	if err != nil {
		fmt.Printf("Could not fetch edited event %s: %s\n", originalID, err)
		return types.NilEvent{}
	}
	if original.Sender != m.Sender {
		return types.NilEvent{}
	}

	msg := m.Content.AsMessage()
	newBody := strings.TrimPrefix(msg.Body, "* ")
	if msg.NewContent != nil {
		newBody = msg.NewContent.Body
	}
	return types.Edit{
		EventToEdit: types.Event{EventId: originalID.String()},
		NewContent:  newBody,
	}
}

func commandCreate(m *event.Event, avatar_url string, as *appservice.AppService) types.Command {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	powerLevel := 0
	pl, err := as.BotIntent().PowerLevels(context.Background(), m.RoomID)
	if err != nil {
		fmt.Printf("Could not get power levels for %s: %s\n", m.RoomID, err)
	} else {
		powerLevel = pl.GetUserLevel(m.Sender)
	}

	return types.Command{
		From: types.MatrixUser{
			MatrixId:        m.Sender.String(),
			DisplayName:     m.Sender.Localpart(),
			PublicAvatarUrl: avatar_url,
			PowerLevel:      powerLevel,
		},
		Args: strings.Split(content.Body, " "),
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}

func fetchReply(roomid id.RoomID, replyid id.EventID, cli *mautrix.Client) *types.Reply {
	evt, err := cli.GetEvent(context.Background(), roomid, replyid)
	if err != nil {
		fmt.Printf("Could not fetch replied-to event %s: %s\n", replyid, err)
		return nil
	}

	var displayname string
	resp, err := cli.GetDisplayName(context.Background(), evt.Sender)
	if err != nil {
		displayname = evt.Sender.Localpart()
	} else {
		displayname = resp.DisplayName
	}

	// GetEvent only fills Content.VeryRaw; parse it so AsMessage() works
	if err := evt.Content.ParseRaw(evt.Type); err != nil {
		fmt.Printf("Could not parse replied-to event %s: %s\n", replyid, err)
		return nil
	}

	msg := evt.Content.AsMessage()
	return &types.Reply{

		FallbackSender: displayname,
		// the message being replied to may itself be a reply with a fallback quote
		FallbackContent: event.TrimReplyFallbackText(msg.Body),
	}
}
