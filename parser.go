package main

import (
	"fmt"
	"os"
	"strings"
)

func parseCmd(cmd string) {
	if len(cmd) < 1 {
		return
	}
	nCmd := strings.Split(cmd, " ")
	switch strings.ToLower(nCmd[0]) {
	case "set":
		set(nCmd[1], nCmd[2])
	case "list":
		list()
	case "get":
		fmt.Println(get(nCmd[1]))
	case "del":
		del(nCmd[1])
		return
	case "exit":
		fmt.Println("Bye!")
		os.Exit(0)
	case "load":
	case "save":
	default:
		fmt.Println("Cmd not found")
	}
}
