package utils

import (
	"context"
	"fmt"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"
)

func DownloadMxcUrl(mxc_url string, cli *mautrix.Client) ([]byte, error) {
	uri, err := id.ParseContentURI(mxc_url)
	if err != nil {
		return make([]byte, 0), fmt.Errorf("Parsing mxc_url %s to content uri: %s", mxc_url, err)
	}
	data, err := cli.DownloadBytes(context.Background(), uri)
	if err != nil {
		return make([]byte, 0), fmt.Errorf("Downloading content uri: %s", err)
	}
	return data, nil
}
