package main

import (
	"fmt"
	"log"

	api "github.com/fortisx/go-sdk"
)

func main() {
	client := api.NewAPI("demo-key")
	res, err := client.Get("ping", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res)
}
