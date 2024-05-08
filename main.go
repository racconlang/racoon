package main

import (
	"fmt"
	"kompyla/repl"
	"os"
	"os/user"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Hello %s welcome to king programming langauge\n", user.Username)
	fmt.Printf("Paint through codes\n")
	repl.Run(os.Stdin, os.Stdout)
}
