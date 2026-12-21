package sender

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/types"
)

func SendMessageCreate(ev *types.MessageCreated, db *sql.DB, discord *discordgo.Session) {
	channel, _ := ev.Channel.(types.DiscordChannel)
	from, _ := ev.From.(types.DiscordGhost)

	row := db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
	var discord_webhook_id string
	row.Scan(&discord_webhook_id)

	st, err := discord.Webhook(discord_webhook_id)
	if err != nil {
		st, err = discord.WebhookCreate(channel.Id, "mtd", "")
		if err != nil {
			log.Printf("could not create webhook in channel %s: %s", channel.Id, err)
			return
		}

		_, err = db.Exec("UPDATE bridges SET discord_webhook_id = $1 WHERE discord_channel_id = $2", st.ID, channel.Id)
		if err != nil {
			log.Printf("could not save webhook id: %s", err)
		}
	}

	var attachments string = ""
	for attachment := range ev.Attachments {
		attachments = fmt.Sprintf("%s ", ev.Attachments[attachment].Url)
	}

	_, err = discord.WebhookExecute(st.ID, st.Token, false, &discordgo.WebhookParams{
		Content:   ev.Content + "\n" + attachments,
		Username:  from.Username,
		AvatarURL: from.ProfileIconURL,
	})

	if err != nil {
		log.Printf("could not execute webhook %s: %s", st.ID, err)
	}
}
