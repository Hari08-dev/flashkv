package commands

import (
	"fmt"
	"strconv"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type ZAddCommand struct {
	BaseCommand
}

func (c *ZAddCommand) Execute(client *client.Client, args []string) {

	if len(args) != 4 {
		fmt.Fprintln(client.Conn, "ERR usage: ZADD <key> <score> <member>")
		return
	}

	score, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		fmt.Fprintln(client.Conn, "ERR invalid score")
		return
	}

	zset, err := c.Store.GetOrCreateZSet(args[1])
	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if zset.Add(args[3], score) {
		fmt.Fprintln(client.Conn, "1")
	} else {
		fmt.Fprintln(client.Conn, "0")
	}
}
