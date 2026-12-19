package discord

import (
	"fmt"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

const (
	A = iota
	Kill
)

func Init_thread(ch chan int) {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	discord, err := discordgo.New("Bot " + os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		fmt.Println(err)
	}
	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		fmt.Println(m.Message.Poll)
	})

	discord.Identify.Intents |= discordgo.IntentMessageContent

	err = discord.Open()
	if err != nil {
		log.Fatalf("could not open session: %s", err)
	}
	fmt.Println("Connected")

	for {
		for v := range ch {
			fmt.Println(v)

			if v == Kill {
				err = discord.Close()
				if err != nil {
					log.Printf("could not close session gracefully: %s", err)
				}
				fmt.Println("Disconnected")
				return
			}
		}
	}

}
