package main

import "fmt"

var cache = map[string]string{}

func main() {
	set("foo", "bar")
	list()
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
