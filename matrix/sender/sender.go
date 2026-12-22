package sender

import (
	"context"
	"database/sql"
	"log"

	"maunium.net/go/mautrix/appservice"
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
	if _, err := ghost.SendText(ctx, id.RoomID(room.Id), ev.Content); err != nil {
		log.Printf("send as %s: %v", from.MatrixId, err)
	}
}
