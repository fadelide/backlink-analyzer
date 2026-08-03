package main

import (
	"log"
	"os"

	"github.com/seo-tools-factory/backlink-analyzer/internal/cli"
)

func main() {
	cmd := cli.NewRootCmd()

	if err := cmd.Execute(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}