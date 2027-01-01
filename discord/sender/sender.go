package sender

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/types"
)

func SendMessage(ev *types.Message, db *sql.DB, discord *discordgo.Session) {
	channel, _ := ev.Channel.(types.DiscordChannel)
	from, _ := ev.From.(types.DiscordGhost)

	var discord_webhook_id string = ""
	db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id).Scan(&discord_webhook_id)

	var webhook *discordgo.Webhook = nil
	var err error

	// If there is a webhook in the db, assign it.
	if discord_webhook_id != "" {
		webhook, err = discord.Webhook(discord_webhook_id)
		var restErr *discordgo.RESTError
		if err != nil && !(errors.As(err, &restErr) && restErr.Message != nil && restErr.Message.Code == discordgo.ErrCodeUnknownWebhook) {
			log.Printf("could not fetch webhook %s: %s", discord_webhook_id, err)
			return
		}
	}

	// Only create a new webhook if none is stored or the stored one no longer exists
	if webhook == nil {
		webhook, err = discord.WebhookCreate(channel.Id, "mtd", "")
		if err != nil {
			log.Printf("could not create webhook in channel %s: %s", channel.Id, err)
			return
		}

		_, err = db.Exec("UPDATE bridges SET discord_webhook_id = $1 WHERE discord_channel_id = $2", webhook.ID, channel.Id)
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
		ev.Content = fmt.Sprintf("> **%s** \n> %s \n%s", ev.Reply.FallbackSender, ev.Reply.FallbackContent, ev.Content)
	}

	event, err := discord.WebhookExecute(webhook.ID, webhook.Token, true, &discordgo.WebhookParams{
		Content:   ev.Content,
		Username:  from.Username,
		AvatarURL: from.ProfileIconURL,
		Files:     attachments,
		AllowedMentions: &discordgo.MessageAllowedMentions{
			Parse: []discordgo.AllowedMentionType{discordgo.AllowedMentionTypeUsers},
		},
	})
	if err != nil {
		log.Printf("could not execute webhook %s: %s", webhook.ID, err)
		return
	}

	_, err = db.ExecContext(context.Background(), "INSERT INTO message_registry (matrix_message_id, discord_message_id, bridge_id) VALUES ($1, $2, $3)", ev.Event.EventId, event.ID, ev.Event.BridgeId)
	if err != nil {
		log.Printf("Could not register message: %s", err)
	}
}

func EditMessage(ev *types.Edit, db *sql.DB, discord *discordgo.Session) {
	var webhookID string
	if err := db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE id = $1", ev.EventToEdit.BridgeId).Scan(&webhookID); err != nil {
		log.Printf("edit: lookup webhook for bridge %s: %v", ev.EventToEdit.BridgeId, err)
		return
	}

	// discord.Webhook returns the token because the bot created this webhook
	wh, err := discord.Webhook(webhookID)
	if err != nil {
		log.Printf("edit: fetch webhook %s: %v", webhookID, err)
		return
	}

	content := convertMentions(ev.NewContent)
	_, err = discord.WebhookMessageEdit(wh.ID, wh.Token, ev.EventToEdit.EventId, &discordgo.WebhookEdit{
		Content: &content,
		AllowedMentions: &discordgo.MessageAllowedMentions{
			Parse: []discordgo.AllowedMentionType{discordgo.AllowedMentionTypeUsers},
		},
	})
	if err != nil {
		log.Printf("edit: edit message %s: %v", ev.EventToEdit.EventId, err)
	}
}

// Turn mentions of bridged Discord ghosts (@_mtd_bot_<id>:domain) into Discord mentions (<@id>)
func convertMentions(s string) string {
	var ghostMention = regexp.MustCompile(fmt.Sprintf(`@_mtd_bot_(\d+):%s`, regexp.QuoteMeta(os.Getenv("HOMESERVER_DOMAIN"))))
	return ghostMention.ReplaceAllString(s, "<@${1}>")
}
