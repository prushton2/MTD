package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"

	"prushton.com/mtd/discord"
	"prushton.com/mtd/matrix"
	"prushton.com/mtd/types"

	_ "github.com/mattn/go-sqlite3"
)

var wg sync.WaitGroup

func main() {
	to_discord := make(chan types.AgnosticEvent, 64)
	fr_discord := make(chan types.AgnosticEvent, 64)

	to_matrix := make(chan types.AgnosticEvent, 64)
	fr_matrix := make(chan types.AgnosticEvent, 64)

	wg.Add(2)
	go func() {
		defer wg.Done()
		discord.Init_thread(to_discord, fr_discord)
	}()

	go func() {
		defer wg.Done()
		matrix.Init_thread(to_matrix, fr_matrix)
	}()

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)

	db, err := sql.Open("sqlite3", "file:mtd.db?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_txlock=immediate")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.ExecContext(context.Background(), `
CREATE TABLE IF NOT EXISTS bridges (
	id                 TEXT PRIMARY KEY
	discord_channel_id TEXT NOT NULL,
	matrix_room_id     TEXT NOT NULL,
	discord_webhook_id TEXT NOT NULL
) STRICT;`)

loop:
	for {
		select {
		case v := <-fr_discord:
			fmt.Print("From discord: ")
			fmt.Println(v)
		case v := <-fr_matrix:
			fmt.Print("From matrix: ")
			fmt.Println(v)
		case <-sigch:
			break loop
		}
	}

	to_discord <- types.Kill{}
	to_matrix <- types.Kill{}

	wg.Wait()
}
