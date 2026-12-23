package discord

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/discord/processor"
	"prushton.com/mtd/discord/sender"
	"prushton.com/mtd/types"
)

func Init_thread(to_discord chan types.AgnosticEvent, fr_discord chan types.AgnosticEvent, db *sql.DB) {
	discord, err := discordgo.New("Bot " + os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		fmt.Println(err)
	}

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == s.State.User.ID || m.WebhookID != "" {
			return
		}
		fr_discord <- processor.ProcessCreate(m, s, db)
	})

	discord.AddHandler(func(s *discordgo.Session, m *discordgo.MessageUpdate) {
		if m.Author == nil || m.Author.ID == s.State.User.ID || m.WebhookID != "" || m.EditedTimestamp == nil {
			return
		}
		fr_discord <- processor.ProcessEdit(m, s, db)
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

		case types.Message:
			sender.SendMessage(&ev, db, discord)

		case types.Edit:
			sender.EditMessage(&ev, db, discord)

		}
	}

	err = discord.Close()
	if err != nil {
		log.Printf("could not close session gracefully: %s", err)
	}
	fmt.Println("Discord Disconnected")
}
