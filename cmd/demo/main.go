package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-research-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "measurement", Priority: 5},
		{ID: "secondary", Action: "measurement", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Research operations: %v\n", result.Accepted)
}
