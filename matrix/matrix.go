package matrix

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
	"prushton.com/mtd/matrix/processor"
	"prushton.com/mtd/types"
)

func Init_thread(to_matrix chan types.AgnosticEvent, fr_matrix chan types.AgnosticEvent, db *sql.DB) {
	reg, _ := appservice.LoadRegistration("appservice.yaml")
	as, err := appservice.CreateFull(appservice.CreateOpts{
		Registration:     reg,
		HomeserverDomain: os.Getenv("HOMESERVER_DOMAIN"),
		HomeserverURL:    os.Getenv("HOMESERVER_URL"),
		HostConfig:       appservice.HostConfig{Hostname: "0.0.0.0", Port: 9005},
	})
	if err != nil {
		panic(err)
	}

	ep := appservice.NewEventProcessor(as)
	ep.On(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		// don't reply to yourself or your ghosts, otherwise bridged messages loop back to discord
		if evt.Sender == as.BotMXID() || strings.HasPrefix(evt.Sender.String(), "@_mtd_") {
			return
		}
		fr_matrix <- processor.Process(evt, as, db)
	})

	go ep.Start(context.Background())
	go as.Start() // runs the HTTP server Synapse pushes to

	ctx := context.Background()

	bot := as.BotIntent() // if _mtd_bot is your sender_localpart
	if err := bot.EnsureRegistered(ctx); err != nil {
		log.Fatalf("register: %v", err)
	}

	fmt.Println("Matrix Connected")

loop:
	for v := range to_matrix {
		switch ev := v.(type) {
		case types.Kill:
			break loop
		case types.SelfMessage:
			room, _ := ev.Channel.(types.MatrixRoom)

			bot.SendText(context.Background(), id.RoomID(room.Id), ev.Content)
		case types.MessageCreated:
			room, _ := ev.Channel.(types.MatrixRoom)
			from, _ := ev.From.(types.MatrixUser)

			ghost := as.Intent(id.UserID(from.MatrixId))
			if ghost == nil { // malformed ID or wrong homeserver domain
				log.Printf("invalid ghost user id %q", from.MatrixId)
				continue
			}
			if err := ghost.SetDisplayName(ctx, from.DisplayName); err != nil {
				log.Printf("set displayname: %v", err)
			}
			if mxc, err := mxcForAvatar(ctx, ghost, db, from.PublicAvatarUrl); err != nil {
				log.Printf("get avatar: %v", err)
			} else if err := ghost.SetAvatarURL(ctx, mxc); err != nil {
				log.Printf("set avatar: %v", err)
			}
			if _, err := ghost.SendText(ctx, id.RoomID(room.Id), ev.Content); err != nil {
				log.Printf("send as %s: %v", from.MatrixId, err)
			}

		}
	}

	as.Stop()
	ep.Stop()
	fmt.Println("Matrix Disconnected")
}
