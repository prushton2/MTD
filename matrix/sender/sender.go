package sender

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/format"
	"maunium.net/go/mautrix/id"
	"prushton.com/mtd/types"
)

func SendMessage(ev *types.Message, as *appservice.AppService, db *sql.DB) {
	ctx := context.Background()

	room, _ := ev.Channel.(types.MatrixRoom)
	from, _ := ev.From.(types.MatrixUser)

	ghost := as.Intent(id.UserID(from.MatrixId))
	if ghost == nil { // malformed ID or wrong homeserver domain
		log.Printf("invalid ghost user id %q", from.MatrixId)
		return
	}
	if err := ghost.SetDisplayName(ctx, from.DisplayName); err != nil {
		log.Printf("set displayname: %v", err)
	}
	if mxc, err := DiscordAvatarToMxc(ctx, ghost, db, from.PublicAvatarUrl); err != nil {
		log.Printf("get avatar: %v", err)
	} else if err := ghost.SetAvatarURL(ctx, mxc); err != nil {
		log.Printf("set avatar: %v", err)
	}

	// 	ev.Content = fmt.Sprintf("> **%s** \n> %s \n\n%s", ev.Reply.Username, ev.Reply.Content, ev.Content)
	// }

	if ev.Content != "" {
		content := format.RenderMarkdown(ev.Content, true, false)
		if ev.Reply != nil {
			// ev.Reply.EventId is the discord message id; find the matrix event it was bridged as.
			// A discord message with attachments maps to several matrix events, so take the first.
			var matrixReplyId string
			err := db.QueryRowContext(ctx, "SELECT matrix_message_id FROM message_registry WHERE discord_message_id = $1 AND bridge_id = $2 ORDER BY id LIMIT 1", ev.Reply.EventId, ev.Event.BridgeId).Scan(&matrixReplyId)
			if err != nil {
				log.Printf("lookup reply target %s: %v", ev.Reply.EventId, err)
			} else {
				content.GetRelatesTo().SetReplyTo(id.EventID(matrixReplyId))
			}
		}
		res, err := ghost.SendMessageEvent(ctx, id.RoomID(room.Id), event.EventMessage, &content)
		if err != nil {
			log.Printf("send as %s: %v", from.MatrixId, err)
			return
		}

		_, err = db.ExecContext(context.Background(), "INSERT INTO message_registry (matrix_message_id, discord_message_id, bridge_id) VALUES ($1, $2, $3)", res.EventID, ev.Event.EventId, ev.Event.BridgeId)
		if err != nil {
			log.Printf("Could not register message: %s", err)
		}
	}

	for _, attachment := range ev.Attachments {
		res, err := sendAttachment(ctx, ghost, id.RoomID(room.Id), attachment)
		if err != nil {
			log.Printf("send attachment %s: %v", attachment.Filename, err)
			return
		}

		_, err = db.ExecContext(context.Background(), "INSERT INTO message_registry (matrix_message_id, discord_message_id, bridge_id) VALUES ($1, $2, $3)", res.EventID, ev.Event.EventId, ev.Event.BridgeId)
		if err != nil {
			log.Printf("Could not register message: %s", err)
		}
	}
}

func sendAttachment(ctx context.Context, ghost *appservice.IntentAPI, roomID id.RoomID, a types.Attachment) (*mautrix.RespSendEvent, error) {
	up, err := ghost.UploadMedia(ctx, mautrix.ReqUploadMedia{
		ContentBytes: a.Data,
		ContentType:  a.ContentType,
		FileName:     a.Filename,
	})
	if err != nil {
		return nil, fmt.Errorf("upload: %w", err)
	}

	msgType := event.MsgFile
	switch {
	case strings.HasPrefix(a.ContentType, "image/"):
		msgType = event.MsgImage
	case strings.HasPrefix(a.ContentType, "video/"):
		msgType = event.MsgVideo
	case strings.HasPrefix(a.ContentType, "audio/"):
		msgType = event.MsgAudio
	}

	res, err := ghost.SendMessageEvent(ctx, roomID, event.EventMessage, &event.MessageEventContent{
		MsgType:  msgType,
		Body:     a.Filename,
		FileName: a.Filename,
		URL:      up.ContentURI.CUString(),
		Info: &event.FileInfo{
			MimeType: a.ContentType,
			Size:     len(a.Data),
		},
	})
	return res, err
}
