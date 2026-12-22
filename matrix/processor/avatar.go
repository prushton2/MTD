package processor

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"
)

func CacheDiscordAvatar(cli *mautrix.Client, db *sql.DB, sender id.UserID) (string, error) {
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
