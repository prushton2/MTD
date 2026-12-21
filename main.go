package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"uuid"

	"prushton.com/mtd/discord"
	"prushton.com/mtd/matrix"
	"prushton.com/mtd/types"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

var wg sync.WaitGroup

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file: ", err)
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
) STRICT;`)
	if err != nil {
		log.Fatal(err)
	}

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
		matrix.Init_thread(to_matrix, fr_matrix)
	}()

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)

loop:
	for {
		select {
		case v := <-fr_discord:
			fmt.Print("From discord: ")
			actOnDiscord(v, to_discord, to_matrix, db)
		case v := <-fr_matrix:
			fmt.Print("From matrix: ")
			actOnMatrix(v, to_discord, to_matrix, db)
		case <-sigch:
			break loop
		}
	}

	to_discord <- types.Kill{}
	to_matrix <- types.Kill{}

	wg.Wait()
}

func actOnDiscord(event types.AgnosticEvent, to_discord chan types.AgnosticEvent, to_matrix chan types.AgnosticEvent, db *sql.DB) {
	switch ev := event.(type) {
	case types.MessageCreated:
		fmt.Println(ev)
	case types.Command:
		channel, ok := ev.Channel.(types.DiscordChannel)
		if !ok || len(ev.Args) < 2 {
			break
		}

		switch ev.Args[1] {
		case "approve":
			_, err := db.Exec("UPDATE bridges SET approved = 1 WHERE discord_channel_id = $1", channel.Id)
			if err != nil {
				log.Fatal(err)
			}
			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "Bridge request approved (if any existed)",
			}
		case "unbridge":
		case "deny":
			_, err := db.Exec("DELETE FROM bridges WHERE discord_channel_id = $1", channel.Id)
			if err != nil {
				log.Fatal(err)
			}
			to_discord <- types.SelfMessage{
				Channel: channel,
				Content: "Bridge request denied (if any existed)",
			}
		}
	}
}

func actOnMatrix(event types.AgnosticEvent, to_discord chan types.AgnosticEvent, to_matrix chan types.AgnosticEvent, db *sql.DB) {
	switch ev := event.(type) {
	case types.MessageCreated:
		fmt.Println(ev)
	case types.Command:
		room, ok := ev.Channel.(types.MatrixRoom)
		if !ok || len(ev.Args) < 3 || ev.Args[1] != "bridge" {
			break
		}

		discord_channel_id := ev.Args[2]

		_, err := db.Exec("INSERT INTO bridges VALUES ($1, $2, $3, $4, 0)", uuid.NewV4(), discord_channel_id, room.Id, "")
		if err != nil {
			log.Fatal(err)
		}

		to_matrix <- types.SelfMessage{
			Channel: room,
			Content: "Asking server for bridge permissions",
		}
	}
}
