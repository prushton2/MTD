package utils

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"
)

func SaveMxcUrlToMedia(mxc_url string, cli *mautrix.Client) (string, error) {
	uri, err := id.ParseContentURI(mxc_url)
	if err != nil {
		return "", fmt.Errorf("Parsing mxc_url %s to content uri: %s", mxc_url, err)
	}
	data, err := cli.DownloadBytes(context.Background(), uri)
	if err != nil {
		return "", fmt.Errorf("Downloading content uri: %s", err)
	}

	sum := sha256.Sum256([]byte(mxc_url))
	name := hex.EncodeToString(sum[:])
	path := filepath.Join("cache/media", name)

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write: %w", err)
	}

	return fmt.Sprintf("%s/cache/media/%s", os.Getenv("MEDIA_SERVER_URL"), name), nil
}
