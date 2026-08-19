package main

import (
	"bufio"
	"fmt"
	"os"
)

var cache = map[string]string{}

func cli() {
	scanner := bufio.NewScanner(os.Stdin)
	for {

		fmt.Printf("> ")
		if !scanner.Scan() {
			fmt.Printf("\nBye!")
			os.Exit(0)
		}
		cmd := scanner.Text()
		parseCmd(cmd)
		if err := scanner.Err(); err != nil {
			fmt.Printf("Failed to scan command. %e", err)
		}
	}
}

func main() {
	cli()
}

func get(k string) string {
	return cache[k]
}
func set(k string, v string) {
	cache[k] = v
}
func del(k string) {
	delete(cache, k)
}

func list() {
	for k, v := range cache {
		fmt.Printf("%s: %s\n", k, v)
	}
}
