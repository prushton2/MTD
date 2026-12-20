package processor

import (
	"encoding/json"
	"fmt"

	"maunium.net/go/mautrix/event"
	"prushton.com/mtd/types"
)

func MessageCreate(m *event.Event) types.MessageCreated {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	return types.MessageCreated{
		From: types.MatrixUser{
			MatrixId: m.Sender.String(),
		},
		Content: content.Body,
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}
