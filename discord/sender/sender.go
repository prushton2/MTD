package sender

import (
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"os"
	"regexp"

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

	var attachments []*discordgo.File = make([]*discordgo.File, 0)
	for i := range ev.Attachments {
		attachment := ev.Attachments[i]
		attachments = append(attachments, &discordgo.File{
			Name:        attachment.Filename,
			ContentType: attachment.ContentType,
			Reader:      bytes.NewReader(attachment.Data),
		})
	}

	// Turn mentions of bridged Discord ghosts (@_mtd_bot_<id>:domain) into Discord mentions (<@id>)
	regex := regexp.MustCompile(fmt.Sprintf(`@_mtd_bot_(\d+):%s`, regexp.QuoteMeta(os.Getenv("HOMESERVER_DOMAIN"))))
	ev.Content = regex.ReplaceAllString(ev.Content, "<@${1}>")

	if ev.Reply != nil {
		ev.Content = fmt.Sprintf("> **%s** \n> %s \n%s", ev.Reply.Username, ev.Reply.Content, ev.Content)
	}

	_, err = discord.WebhookExecute(st.ID, st.Token, false, &discordgo.WebhookParams{
		Content:   ev.Content,
		Username:  from.Username,
		AvatarURL: from.ProfileIconURL,
		Files:     attachments,
	})

	if err != nil {
		log.Printf("could not execute webhook %s: %s", st.ID, err)
	}
}
