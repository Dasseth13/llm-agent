package main

import (
	"fmt"
	"time"
)

const url = "https://www.wagslane.dev/index.xml"

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("This requires a time between requests argument")
	}

	timeBetweenReqs := cmd.args[0]
	parsedTime, err := time.ParseDuration(timeBetweenReqs)
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", parsedTime)

	ticker := time.NewTicker(parsedTime)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}

	return nil
}
