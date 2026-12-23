package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"uuid"

	"prushton.com/mtd/discord"
	"prushton.com/mtd/matrix"
	"prushton.com/mtd/mediaserver"
	"prushton.com/mtd/types"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

var wg sync.WaitGroup

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file: ", err, "\nAssuming environent provided by docker")
	}

	db, err := sql.Open("sqlite3", "file:mtd.db?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_txlock=immediate")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.ExecContext(context.Background(), `
CREATE TABLE IF NOT EXISTS bridges (
	id                 TEXT PRIMARY KEY,
	discord_channel_id TEXT NOT NULL,
	matrix_room_id     TEXT NOT NULL,
	discord_webhook_id TEXT NOT NULL,
	approved           INTEGER NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS matrix_users (
	user_id     TEXT PRIMARY KEY,
	avatar_mxc  TEXT
) STRICT;
CREATE TABLE IF NOT EXISTS discord_avatars (
	avatar_discord_url TEXT PRIMARY KEY,
	avatar_mxc TEXT NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS message_registry (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	matrix_message_id TEXT,
	discord_message_id TEXT,
	bridge_id TEXT
);`)
	if err != nil {
		log.Fatal(err)
	}

	os.MkdirAll("cache/avatars", 0o755)
	os.MkdirAll("cache/media", 0o755)
	media := mediaserver.Start()

	to_discord := make(chan types.AgnosticEvent, 64)
	fr_discord := make(chan types.AgnosticEvent, 64)

	to_matrix := make(chan types.AgnosticEvent, 64)
	fr_matrix := make(chan types.AgnosticEvent, 64)

	wg.Add(2)
	go func() {
		defer wg.Done()
		discord.Init_thread(to_discord, fr_discord, db)
	}()

	go func() {
		defer wg.Done()
		matrix.Init_thread(to_matrix, fr_matrix, db)
	}()

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)

loop:
	for {
		select {
		case v := <-fr_discord:
			actOnDiscord(v, to_discord, to_matrix, db)
		case v := <-fr_matrix:
			actOnMatrix(v, to_discord, to_matrix, db)
		case <-sigch:
			break loop
		}
	}

	to_discord <- types.Kill{}
	to_matrix <- types.Kill{}
	mediaserver.Stop(media)

	wg.Wait()
}

func actOnDiscord(event types.AgnosticEvent, to_discord chan types.AgnosticEvent, to_matrix chan types.AgnosticEvent, db *sql.DB) {
	switch ev := event.(type) {
	case types.Message:
		channel, ok1 := ev.Channel.(types.DiscordChannel)
		from, ok2 := ev.From.(types.DiscordUser)
		if !ok1 || !ok2 {
			break
		}

		var bridge_id string
		err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id).Scan(&bridge_id)
		if errors.Is(err, sql.ErrNoRows) {
			break
		} else if err != nil {
			log.Fatal(err)
		}

		row := db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
		var roomid string
		row.Scan(&roomid)

		ev.Event.BridgeId = bridge_id

		ev.Channel = types.MatrixRoom{
			Id: roomid,
		}

		ev.From = types.MatrixUser{
			MatrixId:        fmt.Sprintf("@_mtd_bot_%s:%s", from.Id, os.Getenv("HOMESERVER_DOMAIN")),
			DisplayName:     from.Username,
			PublicAvatarUrl: from.ProfileIconURL,
		}

		to_matrix <- ev

	case types.Edit:
		var matrix_message_id string
		var bridge_id string
		err := db.QueryRow("SELECT matrix_message_id, bridge_id FROM message_registry WHERE discord_message_id = $1", ev.EventToEdit.EventId).Scan(&matrix_message_id, &bridge_id)
		if errors.Is(err, sql.ErrNoRows) {
			break
		} else if err != nil {
			log.Fatal(err)
		}

		ev.EventToEdit.EventId = matrix_message_id
		ev.EventToEdit.BridgeId = bridge_id

		to_matrix <- ev

	case types.Command:
		channel, ok := ev.Channel.(types.DiscordChannel)
		from, ok2 := ev.From.(types.DiscordUser)
		if !ok || !ok2 || len(ev.Args) < 2 {
			break
		}

		if !from.IsAdmin {
			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "You do not have adequate power (Administrator)",
			}
			break
		}

		switch ev.Args[1] {
		case "approve":
			var id string
			err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				// no row, break
				to_discord <- types.SelfMessage{
					Channel: channel,
					Content: "No pending bridge request",
				}
				break
			} else if err != nil {
				log.Fatal(err)
			}

			_, err = db.Exec("UPDATE bridges SET approved = 1 WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
			if err != nil {
				log.Fatal(err)
			}
			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "Bridge request approved",
			}
		case "unbridge":
			var bridge_id string
			err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id).Scan(&bridge_id)
			if errors.Is(err, sql.ErrNoRows) {
				// no row, break
				to_discord <- types.SelfMessage{
					Channel: channel,
					Content: "This channel isnt bridged",
				}
				break
			} else if err != nil {
				log.Fatal(err)
			}

			row := db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
			var discord_webhook_id string
			row.Scan(&discord_webhook_id)

			to_discord <- types.DiscordDeleteWebhook{
				Id: discord_webhook_id,
			}

			_, err = db.Exec("DELETE FROM bridges WHERE discord_channel_id = $1", channel.Id)
			if err != nil {
				log.Fatal(err)
			}

			_, err = db.Exec("DELETE FROM message_registry WHERE bridge_id = $1", bridge_id)
			if err != nil {
				log.Fatal(err)
			}

			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "Bridge Removed",
			}

		case "deny":
			var id string
			err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				// no row, break
				to_discord <- types.SelfMessage{
					Channel: channel,
					Content: "No pending bridge request",
				}
				break
			} else if err != nil {
				log.Fatal(err)
			}

			_, err = db.Exec("DELETE FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
			if err != nil {
				log.Fatal(err)
			}
			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "Bridge request denied",
			}
		}
	}
}

func actOnMatrix(event types.AgnosticEvent, to_discord chan types.AgnosticEvent, to_matrix chan types.AgnosticEvent, db *sql.DB) {
	switch ev := event.(type) {
	case types.Message:
		room, ok1 := ev.Channel.(types.MatrixRoom)
		from, ok2 := ev.From.(types.MatrixUser)
		if !ok1 || !ok2 {
			break
		}

		var bridge_id string
		err := db.QueryRow("SELECT id FROM bridges WHERE matrix_room_id = $1 AND approved = 1", room.Id).Scan(&bridge_id)
		if errors.Is(err, sql.ErrNoRows) {
			break
		} else if err != nil {
			log.Fatal(err)
		}

		row := db.QueryRow("SELECT discord_channel_id FROM bridges WHERE matrix_room_id = $1 AND approved = 1", room.Id)
		var channelid string
		row.Scan(&channelid)

		ev.Event.BridgeId = bridge_id

		ev.Channel = types.DiscordChannel{
			Id: channelid,
		}

		ev.From = types.DiscordGhost{
			Username:       from.DisplayName,
			ProfileIconURL: from.PublicAvatarUrl,
		}

		to_discord <- ev

	case types.Edit:
		var discord_message_id string
		var bridge_id string
		err := db.QueryRow("SELECT discord_message_id, bridge_id FROM message_registry WHERE matrix_message_id = $1", ev.EventToEdit.EventId).Scan(&discord_message_id, &bridge_id)
		if errors.Is(err, sql.ErrNoRows) {
			break
		} else if err != nil {
			log.Fatal(err)
		}

		ev.EventToEdit.EventId = discord_message_id
		ev.EventToEdit.BridgeId = bridge_id

		to_discord <- ev

	case types.Command:
		room, ok := ev.Channel.(types.MatrixRoom)
		from, ok2 := ev.From.(types.MatrixUser)
		if !ok || !ok2 || len(ev.Args) < 3 || ev.Args[1] != "bridge" {
			break
		}

		if from.PowerLevel < 100 {
			to_matrix <- types.SelfMessage{
				Channel: room,
				Content: "You do not have an adequate power level (>= 100)",
			}
			break
		}

		discord_channel_id := ev.Args[2]

		var row string
		err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 OR matrix_room_id = $2", discord_channel_id, room.Id).Scan(&row)
		if !errors.Is(err, sql.ErrNoRows) {
			to_matrix <- types.SelfMessage{
				Channel: room,
				Content: "This Discord channel or Matrix room is already bridged.",
			}
			break
		}
		if err != nil {
			fmt.Println(err)
		}

		_, err = db.Exec("INSERT INTO bridges VALUES ($1, $2, $3, $4, 0)", uuid.NewV4(), discord_channel_id, room.Id, "")
		if err != nil {
			log.Fatal(err)
		}

		to_matrix <- types.SelfMessage{
			Channel: room,
			Content: "Asking server for bridge permissions",
		}

		to_discord <- types.SelfMessage{
			Channel: types.DiscordChannel{
				Id: discord_channel_id,
			},
			Content: "A Matrix room has requested to bridge. Use !mtd approve or !mtd deny.",
		}
	}
}
