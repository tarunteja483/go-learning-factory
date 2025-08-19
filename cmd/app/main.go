package main

import (
	"fmt"
	"log"

	"go-learning-factory/internal/factory"
	"go-learning-factory/pkg/utils"
)

func main() {

	fmt.Println("Welcome to Go Learning Factory")
	fmt.Println("==============================")

	fmt.Println("Basic factory Demo")
	demonstrateBasicFactory()

	fmt.Println(" Advanced Factory with Validation:")
	demonstrateAdvancedFactory()

	fmt.Println("Budget-Based Factory:")
	demonstrateBudgetFactory()

	fmt.Println("Done!")

}

func demonstrateBasicFactory() {
	vehicles := []struct {
		vehicleType string
		brand       string
		model       string
	}{
		{"car", "Toyota", "Camry"},
		{"truck", "Ford", "F-150"},
		{"motorcycle", "Honda", "CBR600"},
		{"suv", "BMW", "X5"},
	}

	for _, v := range vehicles {
		vehicle := factory.CreateVehicle(v.vehicleType, v.brand, v.model)
		vehicle.DisplaySummary()
	}
}

func demonstrateAdvancedFactory() {
	testCases := []struct {
		vehicleType string
		brand       string
		model       string
		expectError bool
	}{
		{"car", "Tesla", "Model 3", false},
		{"", "Ford", "Mustang", true},            // Empty type
		{"car", "", "Civic", true},               // Empty brand
		{"invalidtype", "Honda", "Accord", true}, // Invalid type
	}

	for _, tc := range testCases {
		vehicle, err := factory.CreateVehicleWithValidation(tc.vehicleType, tc.brand, tc.model)

		if tc.expectError {
			if err != nil {
				fmt.Printf("Expected error: %v\n", err)
			} else {
				fmt.Printf("Expected error but got vehicle: %s\n", vehicle.GetSummary())
			}
		} else {
			if err != nil {
				fmt.Printf("Unexpected error: %v\n", err)
			} else {
				fmt.Printf("%s\n", vehicle.GetSummary())
			}
		}
	}
}

func demonstrateBudgetFactory() {
	budgets := []float64{60000, 35000, 18000, 8000, 500}

	for _, budget := range budgets {
		// Validate budget first
		if !utils.IsValidBudget(budget) {
			fmt.Printf("Invalid budget: $%.2f\n", budget)
			continue
		}

		vehicle := factory.CreateVehicleByBudget(budget, "AutoBrand")
		formatted := utils.FormatCurrency(vehicle.Price)

		fmt.Printf("Budget $%s → %s %s (%s)\n",
			utils.FormatCurrency(budget),
			vehicle.Brand,
			vehicle.VType,
			formatted)
	}
}

func init() {
	// Configure logging
	log.SetPrefix("🔧 ")
	log.SetFlags(log.Ltime | log.Lshortfile)
}
