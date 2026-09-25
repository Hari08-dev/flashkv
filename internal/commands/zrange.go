package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type ZRangeCommand struct {
	BaseCommand
}

func (c *ZRangeCommand) Execute(client *client.Client, args []string) {

	if len(args) != 4 && len(args) != 5 {
		fmt.Fprintln(client.Conn, "ERR usage: ZRANGE <key> <start> <stop> [WITHSCORES]")
		return
	}

	start, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Fprintln(client.Conn, "ERR invalid start index")
		return
	}

	stop, err := strconv.Atoi(args[3])
	if err != nil {
		fmt.Fprintln(client.Conn, "ERR invalid stop index")
		return
	}

	withScores := false
	if len(args) == 5 {
		if strings.EqualFold(args[4], "WITHSCORES") {
			withScores = true
		} else {
			fmt.Fprintln(client.Conn, "ERR syntax error")
			return
		}
	}

	zset, err := c.Store.GetZSet(args[1])
	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if zset == nil {
		fmt.Fprintln(client.Conn, "(empty set)")
		return
	}

	entries := zset.Range(start, stop)
	if len(entries) == 0 {
		fmt.Fprintln(client.Conn, "(empty set)")
		return
	}

	for i, e := range entries {
		if withScores {
			fmt.Fprintf(client.Conn, "%d) %s : %s\n", i+1, e.Member, strconv.FormatFloat(e.Score, 'f', -1, 64))
		} else {
			fmt.Fprintf(client.Conn, "%d) %s\n", i+1, e.Member)
		}
	}
}
