package processor

import (
	"encoding/json"
	"fmt"
	"strings"

	"maunium.net/go/mautrix/event"
	"prushton.com/mtd/types"
)

func Process(m *event.Event) types.AgnosticEvent {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	if strings.HasPrefix(content.Body, "!mtd") {
		return commandCreate(m)
	}

	return messageCreate(m)
}

func messageCreate(m *event.Event) types.MessageCreated {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	return types.MessageCreated{
		From: types.MatrixUser{
			MatrixId:    m.Sender.String(),
			DisplayName: m.Sender.Localpart(),
		},
		Content: content.Body,
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}

func commandCreate(m *event.Event) types.Command {
	var content struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(m.Content.VeryRaw, &content); err != nil {
		fmt.Println("failed to parse message content:", err)
	}

	return types.Command{
		From: types.MatrixUser{
			MatrixId: m.Sender.String(),
		},
		Args: strings.Split(content.Body, " "),
		Channel: types.MatrixRoom{
			Id: string(m.RoomID),
		},
	}
}
