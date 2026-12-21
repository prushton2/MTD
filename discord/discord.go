package discord

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"prushton.com/mtd/discord/processor"
	"prushton.com/mtd/types"
)

func Init_thread(to_discord chan types.AgnosticEvent, fr_discord chan types.AgnosticEvent, db *sql.DB) {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	discord, err := discordgo.New("Bot " + os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		fmt.Println(err)
	}

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == s.State.User.ID || m.WebhookID != "" {
			return
		}
		fr_discord <- processor.Process(m)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageDelete) {
		// fr_discord <- processor.Process(m)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageDeleteBulk) {
		// fr_discord <- processor.Process(m)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageReactionAdd) {
		// fr_discord <- processor.Process(m)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageReactionRemove) {
		// fr_discord <- processor.Process(m)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.InteractionCreate) {
		// fr_discord <- processor.Process(m)
	})

	discord.Identify.Intents |= discordgo.IntentMessageContent

	err = discord.Open()
	if err != nil {
		log.Fatalf("could not open session: %s", err)
	}
	fmt.Println("Discord Connected")

loop:
	for v := range to_discord {
		switch ev := v.(type) {
		case types.Kill:
			break loop
		case types.DiscordDeleteWebhook:
			discord.WebhookDelete(ev.Id)
		case types.SelfMessage:
			channel, _ := ev.Channel.(types.DiscordChannel)

			discord.ChannelMessageSend(
				channel.Id,
				ev.Content,
			)

		case types.MessageCreated:
			channel, _ := ev.Channel.(types.DiscordChannel)
			from, _ := ev.From.(types.DiscordGhost)

			row := db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
			var discord_webhook_id string
			row.Scan(&discord_webhook_id)

			fmt.Printf("Webhook id: %s\n", discord_webhook_id)

			st, err := discord.Webhook(discord_webhook_id)
			if err != nil {
				st, err = discord.WebhookCreate(channel.Id, "mtd", "")
				if err != nil {
					log.Printf("could not create webhook in channel %s: %s", channel.Id, err)
					continue
				}

				_, err = db.Exec("UPDATE bridges SET discord_webhook_id = $1 WHERE discord_channel_id = $2", st.ID, channel.Id)
				if err != nil {
					log.Printf("could not save webhook id: %s", err)
				}
			}

			_, err = discord.WebhookExecute(st.ID, st.Token, false, &discordgo.WebhookParams{
				Content:  ev.Content,
				Username: from.Username,
			})
			if err != nil {
				log.Printf("could not execute webhook %s: %s", st.ID, err)
			}

		}
	}

	err = discord.Close()
	if err != nil {
		log.Printf("could not close session gracefully: %s", err)
	}
	fmt.Println("Discord Disconnected")
}
