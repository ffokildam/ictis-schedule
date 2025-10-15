package main

import (
	"context"
	"github.com/ffokildam/ictis-schedule/internal/run"
	"log"
)

func main() {
	ctx := context.Background()
	err := run.Run(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
