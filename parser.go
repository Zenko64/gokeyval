package main

import (
	"fmt"
	"strings"
)

func parseCmd(cmd string) {
	nCmd := strings.Split(cmd, " ")
	switch strings.ToLower(nCmd[0]) {
	case "set":
		set(nCmd[1], nCmd[2])
		fmt.Print("success")
	case "list":
		list()
	case "get":
		fmt.Println(get(nCmd[1]))
	case "del":
		del(nCmd[1])
		fmt.Print("success")
	default:
		fmt.Print("Cmd not found")
	}
}
