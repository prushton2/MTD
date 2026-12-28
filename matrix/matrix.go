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
	"maunium.net/go/mautrix/format"
	"maunium.net/go/mautrix/id"
	"prushton.com/mtd/matrix/processor"
	"prushton.com/mtd/matrix/sender"
	"prushton.com/mtd/types"
)

func InitThread(to_matrix chan types.AgnosticEvent, fr_matrix chan types.AgnosticEvent, db *sql.DB) {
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

	ep.On(event.StateMember, func(ctx context.Context, evt *event.Event) {
		if evt.GetStateKey() == as.BotClient().UserID.String() &&
			evt.Content.AsMember().Membership == event.MembershipInvite {
			// evt.Sender is the inviter, evt.RoomID is the room
			if _, err := as.BotClient().JoinRoomByID(ctx, evt.RoomID); err != nil {
				log.Printf("failed to join %s: %v", evt.RoomID, err)
			}
		}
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
			content := format.RenderMarkdown(ev.Content, true, false)
			if _, err := bot.SendMessageEvent(ctx, id.RoomID(room.Id), event.EventMessage, &content); err != nil {
				log.Printf("send self message to %s: %v", room.Id, err)
			}

		case types.Message:
			sender.SendMessage(&ev, as, db)

		case types.Edit:
			sender.EditMessage(&ev, as, db)
		}
	}

	as.Stop()
	ep.Stop()
	fmt.Println("Matrix Disconnected")
}
