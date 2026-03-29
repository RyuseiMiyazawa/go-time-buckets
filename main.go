package main

import "fmt"

func bucket(seconds int) string {
	if seconds < 60 {
		return "short"
	}
	if seconds < 300 {
		return "medium"
	}
	return "long"
}

func main() {
	fmt.Println(bucket(30))
}
