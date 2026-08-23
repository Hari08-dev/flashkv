package commands

import (
	"fmt"

	"github.com/Hari08-dev/flashkv/internal/client"
)

type LLenCommand struct {
	BaseCommand
}

func (c *LLenCommand) Execute(client *client.Client, args []string) {

	if len(args) != 2 {
		fmt.Fprintln(client.Conn, "ERR usage: LLEN <key>")
		return
	}

	key := args[1]

	list, err := c.Store.GetList(key)

	if err != nil {
		fmt.Fprintln(client.Conn, err)
		return
	}

	if list == nil {
		fmt.Fprintln(client.Conn, 0)
		return
	}

	fmt.Fprintln(client.Conn, list.Len())
}
