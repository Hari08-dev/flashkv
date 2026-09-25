package commands

import (
	"fmt"
	"strconv"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type ZScoreCommand struct {
	BaseCommand
}

func (c *ZScoreCommand) Execute(client *client.Client, args []string) {

	if len(args) != 3 {
		fmt.Fprintln(client.Conn, "ERR usage: ZSCORE <key> <member>")
		return
	}

	zset, err := c.Store.GetZSet(args[1])
	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if zset == nil {
		fmt.Fprintln(client.Conn, "(nil)")
		return
	}

	score, ok := zset.Score(args[2])
	if !ok {
		fmt.Fprintln(client.Conn, "(nil)")
		return
	}

	fmt.Fprintln(client.Conn, strconv.FormatFloat(score, 'f', -1, 64))
}
