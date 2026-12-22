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
	"prushton.com/mtd/matrix/sender"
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
			sender.SendMessageCreate(&ev, as, db)
		}
	}

	as.Stop()
	ep.Stop()
	fmt.Println("Matrix Disconnected")
}
