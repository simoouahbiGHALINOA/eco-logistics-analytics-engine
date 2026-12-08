package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-logistics-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "movement", Priority: 5},
		{ID: "secondary", Action: "movement", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Logistics operations: %v\n", result.Accepted)
}
