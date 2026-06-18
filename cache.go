package main

import "fmt"

var cache = map[string]string{}

func set(key, value string) {
	cache[key] = value
}

func get(key string) string {
	return cache[key]
}

func main() {
	set("user", "nolan")
	fmt.Println(get("user"))
}
