package main

import (
	"fmt"
	"os"

	"github.com/Bz-Lxt/redact"
)

func main() {
	m := redact.New()
	if err := m.Add("token", "secret"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := "secret"
	if len(os.Args) > 1 {
		text = os.Args[1]
	}
	fmt.Println(m.Apply(text))
}
