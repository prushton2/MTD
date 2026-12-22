package sender

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/id"
)

var avatarClient = &http.Client{Timeout: 10 * time.Second}

// mxcForAvatar uploads a Discord avatar to the homeserver, or reuses the earlier upload.
func DiscordAvatarToMxc(ctx context.Context, ghost *appservice.IntentAPI, db *sql.DB, url string) (id.ContentURI, error) {
	var cached string
	err := db.QueryRowContext(ctx, "SELECT avatar_mxc FROM discord_avatars WHERE avatar_discord_url = $1", url).Scan(&cached)
	if err == nil {
		return id.ParseContentURI(cached)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return id.ContentURI{}, fmt.Errorf("query: %w", err)
	}

	resp, err := avatarClient.Get(url)
	if err != nil {
		return id.ContentURI{}, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return id.ContentURI{}, fmt.Errorf("download: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return id.ContentURI{}, fmt.Errorf("download: %w", err)
	}

	up, err := ghost.UploadMedia(ctx, mautrix.ReqUploadMedia{
		ContentBytes: data,
		ContentType:  resp.Header.Get("Content-Type"),
	})
	if err != nil {
		return id.ContentURI{}, fmt.Errorf("upload: %w", err)
	}

	_, err = db.ExecContext(ctx, "INSERT INTO discord_avatars (avatar_discord_url, avatar_mxc) VALUES ($1, $2)", url, up.ContentURI.String())
	if err != nil {
		return id.ContentURI{}, fmt.Errorf("save: %w", err)
	}
	return up.ContentURI, nil
}
