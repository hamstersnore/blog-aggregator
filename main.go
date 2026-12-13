package main

import (
	"fmt"
	"os"

	"github.com/hamstersnore/blog-aggregator/internal/config"
)

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(100)
	}
	c.SetUser("hamstersnore")
	c, err = config.Read()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(100)
	}
	fmt.Printf("%+v", c)
}
