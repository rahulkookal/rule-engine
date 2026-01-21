package main

import (
	"flag"
	"fmt"
	"log"

	"rahulkookal.com/rule-engine/internal/domain"
	"rahulkookal.com/rule-engine/internal/engine"
	"rahulkookal.com/rule-engine/internal/factory"
)

func main() {
	// CLI flags
	amount := flag.Float64("amount", 0, "Transaction amount")
	velocity := flag.Int("velocity", 0, "Transaction velocity")
	ip := flag.String("ip", "", "Client IP address")

	flag.Parse()

	// Basic validation
	if *ip == "" {
		log.Fatal("ip is required")
	}

	// Load rules
	rules, err := factory.LoadRulesFromDir("config/rules")
	if err != nil {
		log.Fatalf("failed to load rules: %v", err)
	}

	engine := engine.NewRuleEngine(rules)

	ctx := domain.Context{
		Amount:   *amount,
		Velocity: *velocity,
		IP:       *ip,
	}

	decision, reasons := engine.Evaluate(ctx)

	printDecision(decision, reasons)
}

func printDecision(decision string, reasons []string) {
	fmt.Println("Decision Summary")
	fmt.Println("----------------")
	fmt.Printf("Decision : %s\n", decision)

	if len(reasons) == 0 {
		fmt.Println("Reasons  : None")
		return
	}

	fmt.Println("Reasons  :")
	for i, r := range reasons {
		fmt.Printf("  %d. %s\n", i+1, r)
	}
}
