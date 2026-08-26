package commands

import (
	"fmt"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type UnsubscribeCommand struct {
	BaseCommand
}

func (c *UnsubscribeCommand) Execute(client *client.Client, args []string) {

	if len(args) != 2 {
		fmt.Fprintln(client.Conn, "ERR usage: UNSUBSCRIBE <channel>")
		return
	}

	channel := args[1]

	c.PubSub.Unsubscribe(channel, client)

	fmt.Fprintf(
		client.Conn,
		"Unsubscribed from %s\n",
		channel,
	)
}
