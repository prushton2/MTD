package discord

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"prushton.com/mtd/discord/processor"
	"prushton.com/mtd/discord/sender"
	"prushton.com/mtd/types"
)

func InitThread(to_discord chan types.AgnosticEvent, fr_discord chan types.AgnosticEvent, to_matrix chan types.AgnosticEvent, db *sql.DB) {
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

	unregisterAllCommands(discord, "")
	registerCommands(discord, to_matrix, db)

loop:
	for v := range to_discord {
		switch ev := v.(type) {
		case types.Kill:
			break loop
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

func registerCommands(s *discordgo.Session, to_matrix chan types.AgnosticEvent, db *sql.DB) {

	var (
		commands = []*discordgo.ApplicationCommand{
			{
				Name:        "bridge",
				Description: "Manage this channel's bridge",
				Options: []*discordgo.ApplicationCommandOption{
					{
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Name:        "approve",
						Description: "Approve an incoming bridge request",
					},
					{
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Name:        "deny",
						Description: "Deny an incoming bridge request",
					},
					{
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Name:        "remove",
						Description: "Remove this channel's bridge",
					},
					{
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Name:        "help",
						Description: "View bridging instructions",
					},
				},
			},
		}
		commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
			"bridge": func(s *discordgo.Session, i *discordgo.InteractionCreate) {

				channel := types.DiscordChannel{
					Id: i.ChannelID,
				}

				if i.Member == nil ||
					i.Member.Permissions&discordgo.PermissionAdministrator == 0 {
					s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "This command can only be used in a dicord channel with administrator permissions",
						},
					})
					return
				}

				sub := i.ApplicationCommandData().Options[0]

				switch sub.Name {
				case "approve":
					var id string
					err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id).Scan(&id)
					if errors.Is(err, sql.ErrNoRows) {
						// no row, break
						s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
							Type: discordgo.InteractionResponseChannelMessageWithSource,
							Data: &discordgo.InteractionResponseData{
								Content: "No bridge request found. Use `!mtd bridge " + channel.Id + "` on the Matrix room to create the bridge",
							},
						})
						return
					} else if err != nil {
						log.Fatal(err)
					}

					_, err = db.Exec("UPDATE bridges SET approved = 1 WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
					if err != nil {
						log.Fatal(err)
					}

					row := db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
					var matrix_room_id string
					row.Scan(&matrix_room_id)

					to_matrix <- types.SelfMessage{
						Channel: types.MatrixRoom{
							Id: matrix_room_id,
						},
						Content: "Room bridged with Discord Channel",
					}

					s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Bridge request approved!",
						},
					})

				case "deny":
					var id string
					err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id).Scan(&id)
					if errors.Is(err, sql.ErrNoRows) {
						// no row, break
						s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
							Type: discordgo.InteractionResponseChannelMessageWithSource,
							Data: &discordgo.InteractionResponseData{
								Content: "No bridge request found.",
							},
						})
						return
					} else if err != nil {
						log.Fatal(err)
					}

					row := db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
					var matrix_room_id string
					row.Scan(&matrix_room_id)

					_, err = db.Exec("DELETE FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
					if err != nil {
						log.Fatal(err)
					}

					to_matrix <- types.SelfMessage{
						Channel: types.MatrixRoom{
							Id: matrix_room_id,
						},
						Content: "Bridge Request Denied :(",
					}

					s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Bridge Request Denied",
						},
					})
				case "remove":
					var bridge_id string
					err := db.QueryRow("SELECT id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id).Scan(&bridge_id)
					if errors.Is(err, sql.ErrNoRows) {
						// no row, break
						s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
							Type: discordgo.InteractionResponseChannelMessageWithSource,
							Data: &discordgo.InteractionResponseData{
								Content: "This channel isnt bridged.",
							},
						})
						return
					} else if err != nil {
						log.Fatal(err)
					}

					row := db.QueryRow("SELECT discord_webhook_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
					var discord_webhook_id string
					row.Scan(&discord_webhook_id)

					s.WebhookDelete(discord_webhook_id)

					row = db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
					var matrix_room_id string
					row.Scan(&matrix_room_id)

					_, err = db.Exec("DELETE FROM bridges WHERE discord_channel_id = $1", channel.Id)
					if err != nil {
						log.Fatal(err)
					}

					_, err = db.Exec("DELETE FROM message_registry WHERE bridge_id = $1", bridge_id)
					if err != nil {
						log.Fatal(err)
					}

					to_matrix <- types.SelfMessage{
						Channel: types.MatrixRoom{
							Id: matrix_room_id,
						},
						Content: "Bridge Removed",
					}

					s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Bridge Removed",
						},
					})
				case "help":
					row := db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 1", channel.Id)
					var bridged_channel string
					row.Scan(&bridged_channel)

					row = db.QueryRow("SELECT matrix_room_id FROM bridges WHERE discord_channel_id = $1 AND approved = 0", channel.Id)
					var unbridged_channel string
					row.Scan(&unbridged_channel)

					var prepend string = "This channel currently is not bridged, Heres how to bridge it:\n\n"
					if bridged_channel != "" {
						prepend = "This channel is currently bridged to a Matrix room. To bridge another room and channel, do the following:\n\n"
					}
					if unbridged_channel != "" {
						prepend = "This channel has a bridge request waiting. Use `/bridge approve` to approve it, or follow the instructions to bridge another room and channel:\n\n"
					}

					if bridged_channel == "" && unbridged_channel == "" {
						s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
							Type: discordgo.InteractionResponseChannelMessageWithSource,
							Data: &discordgo.InteractionResponseData{
								Content: prepend +
									"* Identify a Matrix room you want to bridge this channel to\n" +
									"* In the Matrix room, type `!mtd bridge " + i.ChannelID + "`\n" +
									"* The Discord channel will ask for approval\n" +
									"* Type `/bridge approve` or `/bridge deny` in Discord to approve or deny the request\n" +
									"* Test the bridging works!\n\n" +
									"To unbridge, use `/bridge remove` in the Discord server",
							},
						})
						return
					}

					s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: prepend +
								"* Identify a Discord channel and Matrix room you want to bridge\n" +
								"* Copy the Discord channel ID\n" +
								"* In the Matrix room, type `!mtd bridge <channel id>`\n" +
								"* The Discord channel will ask for approval\n" +
								"* Type `/bridge approve` or `/bridge deny` in Discord to approve or deny the request\n" +
								"* Test the bridging works!\n\n" +
								"To unbridge, use `/bridge remove` in the Discord server",
						},
					})
				}

			},
		}
	)

	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, v := range commands {
		cmd, err := s.ApplicationCommandCreate(s.State.User.ID, "", v)
		if err != nil {
			log.Panicf("Cannot create '%v' command: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}

	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})
}

func unregisterAllCommands(s *discordgo.Session, guildID string) error {
	_, err := s.ApplicationCommandBulkOverwrite(
		s.State.User.ID,
		guildID,
		[]*discordgo.ApplicationCommand{},
	)
	return err
}
