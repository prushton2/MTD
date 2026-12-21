package processor

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
	"prushton.com/mtd/types"
	"prushton.com/mtd/utils"
)

func Process(m *event.Event, as *appservice.AppService, db *sql.DB) types.AgnosticEvent {
	// Ensure body is parseable
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	avatar_url, err := cacheDiscordAvatar(as.BotClient(), db, m.Sender)
	if err != nil {
		fmt.Printf("Could not get avatar url %s\n", err)
	}

	if strings.HasPrefix(content.Body, "!mtd") {
		return commandCreate(m, avatar_url)
	}

	return messageCreate(m, avatar_url, as.BotClient())
}

func messageCreate(m *event.Event, avatar_url string, cli *mautrix.Client) types.MessageCreated {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	attachments := make([]types.Attachment, 0)
	if m.Content.AsMessage().MsgType.IsMedia() {
		url, err := utils.SaveMxcUrlToMedia(string(m.Content.AsMessage().URL), cli)
		if err != nil {
			fmt.Printf("Error saving image: %s\n", err)
		}
		attachments = append(attachments, types.Attachment{
			Url: url,
		})
	}

	return types.MessageCreated{
		From: types.MatrixUser{
			MatrixId:        m.Sender.String(),
			DisplayName:     m.Sender.Localpart(),
			PublicAvatarUrl: avatar_url,
		},
		Content:     content.Body,
		Attachments: attachments,
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}

func commandCreate(m *event.Event, avatar_url string) types.Command {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	return types.Command{
		From: types.MatrixUser{
			MatrixId:        m.Sender.String(),
			DisplayName:     m.Sender.Localpart(),
			PublicAvatarUrl: avatar_url,
		},
		Args: strings.Split(content.Body, " "),
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}

func cacheDiscordAvatar(cli *mautrix.Client, db *sql.DB, sender id.UserID) (string, error) {
	var ctx = context.Background()
	mxc, err := cli.GetAvatarURL(ctx, sender)
	if err != nil {
		return "", fmt.Errorf("get avatar: %w", err)
	}
	if mxc.IsEmpty() {
		return "", nil // no avatar: leave AvatarURL empty
	}

	sum := sha256.Sum256([]byte(mxc.String()))
	name := hex.EncodeToString(sum[:])
	path := filepath.Join("cache/avatars", name)

	var cached string
	err = db.QueryRowContext(ctx, "SELECT avatar_mxc FROM matrix_users WHERE user_id = $1", sender.String()).Scan(&cached)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("query: %w", err)
	}
	if cached == mxc.String() {
		if _, err := os.Stat(path); err == nil {
			return fmt.Sprintf("%s/cache/avatars/%s", os.Getenv("MEDIA_SERVER_URL"), name), nil // already cached
		}
	}

	data, err := cli.DownloadBytes(ctx, mxc)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write: %w", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO matrix_users (user_id, avatar_mxc) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET avatar_mxc = EXCLUDED.avatar_mxc`,
		sender.String(), mxc.String())
	if err != nil {
		return "", fmt.Errorf("save: %w", err)
	}
	return fmt.Sprintf("%s/cache/avatars/%s", os.Getenv("MEDIA_SERVER_URL"), name), nil
}
