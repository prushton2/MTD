package discord

import (
	"fmt"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"prushton.com/mtd/discord/processor"
	"prushton.com/mtd/types"
)

const (
	A = iota
	Kill
)

func Init_thread(to_discord chan int, fr_discord chan types.AgnosticEvent) {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	discord, err := discordgo.New("Bot " + os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		fmt.Println(err)
	}

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		fr_discord <- processor.MessageCreate(m)
	})

	discord.Identify.Intents |= discordgo.IntentMessageContent

	err = discord.Open()
	if err != nil {
		log.Fatalf("could not open session: %s", err)
	}
	fmt.Println("Connected")

loop:
	for {
		for v := range to_discord {
			if v == Kill {
				break loop
			}
		}
	}

	err = discord.Close()
	if err != nil {
		log.Printf("could not close session gracefully: %s", err)
	}
	fmt.Println("Disconnected")
}
