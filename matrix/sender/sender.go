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

func SendMessageCreate(ev *types.MessageCreated, as *appservice.AppService, db *sql.DB) {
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

	if ev.Reply != nil {
		ev.Content = fmt.Sprintf("> **%s** \n> %s \n\n%s", ev.Reply.Username, ev.Reply.Content, ev.Content)
	}

	if ev.Content != "" {
		content := format.RenderMarkdown(ev.Content, true, false)
		if _, err := ghost.SendMessageEvent(ctx, id.RoomID(room.Id), event.EventMessage, &content); err != nil {
			log.Printf("send as %s: %v", from.MatrixId, err)
		}
	}

	for _, attachment := range ev.Attachments {
		if err := sendAttachment(ctx, ghost, id.RoomID(room.Id), attachment); err != nil {
			log.Printf("send attachment %s: %v", attachment.Filename, err)
		}
	}
}

func sendAttachment(ctx context.Context, ghost *appservice.IntentAPI, roomID id.RoomID, a types.Attachment) error {
	up, err := ghost.UploadMedia(ctx, mautrix.ReqUploadMedia{
		ContentBytes: a.Data,
		ContentType:  a.ContentType,
		FileName:     a.Filename,
	})
	if err != nil {
		return fmt.Errorf("upload: %w", err)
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

	_, err = ghost.SendMessageEvent(ctx, roomID, event.EventMessage, &event.MessageEventContent{
		MsgType:  msgType,
		Body:     a.Filename,
		FileName: a.Filename,
		URL:      up.ContentURI.CUString(),
		Info: &event.FileInfo{
			MimeType: a.ContentType,
			Size:     len(a.Data),
		},
	})
	return err
}
