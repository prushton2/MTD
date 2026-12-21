package matrix

import (
	"context"
	"fmt"
	"log"
	"os"

	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
	"prushton.com/mtd/matrix/processor"
	"prushton.com/mtd/types"
)

func Init_thread(to_matrix chan types.AgnosticEvent, fr_matrix chan types.AgnosticEvent) {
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
		// don't reply to yourself
		if evt.Sender == as.BotMXID() {
			return
		}
		fr_matrix <- processor.Process(evt)
	})

	go ep.Start(context.Background())
	go as.Start() // runs the HTTP server Synapse pushes to

	ctx := context.Background()
	// roomID := id.RoomID("!lpuwPfZxAhYznlmAfm:matrix.prushton.com")

	bot := as.BotIntent() // if _mtd_bot is your sender_localpart
	if err := bot.EnsureRegistered(ctx); err != nil {
		log.Fatalf("register: %v", err)
	}
	// if err := bot.EnsureJoined(ctx, roomID); err != nil {
	// 	log.Fatalf("join: %v", err)
	// }
	// if _, err := bot.SendText(ctx, roomID, "hi, I'm MTD"); err != nil {
	// 	log.Fatalf("send: %v", err)
	// }

	fmt.Println("Matrix Connected")

loop:
	for v := range to_matrix {
		switch ev := v.(type) {
		case types.Kill:
			break loop
		case types.SelfMessage:
			room, _ := ev.Channel.(types.MatrixRoom)

			bot.SendText(context.Background(), id.RoomID(room.Id), ev.Content)
		}
	}

	as.Stop()
	ep.Stop()
	fmt.Println("Matrix Disconnected")
}
