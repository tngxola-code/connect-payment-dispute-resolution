package main

import (
	"encoding/json"
	"log"
	"os"

	dispute "github.com/tngxola-code/connect-payment-dispute-resolution"
)

func main() {
	service := dispute.NewService()
	const reference = "synthetic-1500"
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	for i := 0; i < 2; i++ {
		_, created, err := service.Escalate(reference)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("contact %d created a new case: %t", i+1, created)
	}
	for _, event := range []dispute.Evidence{
		{ID: "settled-02", Version: 2, Outcome: dispute.Credited},
		{ID: "late-01", Version: 1, Outcome: dispute.Pending},
		{ID: "conflict-03", Version: 3, Outcome: dispute.Reversed},
	} {
		result, err := service.Observe(reference, event)
		if err != nil {
			log.Fatal(err)
		}
		if err := encoder.Encode(result); err != nil {
			log.Fatal(err)
		}
	}
}
