package commands

import (
	"fmt"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type ZCardCommand struct {
	BaseCommand
}

func (c *ZCardCommand) Execute(client *client.Client, args []string) {

	if len(args) != 2 {
		fmt.Fprintln(client.Conn, "ERR usage: ZCARD <key>")
		return
	}

	zset, err := c.Store.GetZSet(args[1])
	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if zset == nil {
		fmt.Fprintln(client.Conn, 0)
		return
	}

	fmt.Fprintln(client.Conn, zset.Len())
}
