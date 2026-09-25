package commands

import (
	"fmt"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type ZRemCommand struct {
	BaseCommand
}

func (c *ZRemCommand) Execute(client *client.Client, args []string) {

	if len(args) != 3 {
		fmt.Fprintln(client.Conn, "ERR usage: ZREM <key> <member>")
		return
	}

	zset, err := c.Store.GetZSet(args[1])
	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if zset == nil {
		fmt.Fprintln(client.Conn, "0")
		return
	}

	if zset.Remove(args[2]) {
		fmt.Fprintln(client.Conn, "1")
	} else {
		fmt.Fprintln(client.Conn, "0")
	}
}
