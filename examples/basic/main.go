package main

import (
	"log"

	"github.com/coderianx/shield"
	"github.com/coderianx/shield/logger"
	"github.com/coderianx/shield/waf"
)

func main() {

	s, err := shield.New(shield.Config{
		Listen:   ":3000",
		Upstream: "http://localhost:8080",

		Logger: logger.Config{
			Enabled: true,
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	// Open XSS Filter
	s.Use(waf.Default())

	log.Println(" Shield running on :3000")
	log.Println(" Proxying to :8080")

	log.Fatal(s.ListenAndServe())
}
