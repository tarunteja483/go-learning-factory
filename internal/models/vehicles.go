// Package models contains the core data structures and business logic
package models

import (
	"fmt"
	"strings"
	"time"
)

// Vehicle represents a vehicle with all its properties
type Vehicle struct {
	ID          string    `json:"id"`
	Brand       string    `json:"brand"`
	Model       string    `json:"model"`
	VType       string    `json:"type"`
	Price       float64   `json:"price"`
	Features    []string  `json:"features"`
	CreatedAt   time.Time `json:"created_at"`
	IsAvailable bool      `json:"is_available"`
}

// VehicleSpecs holds technical specifications
type VehicleSpecs struct {
	Engine       string  `json:"engine"`
	Horsepower   int     `json:"horsepower"`
	FuelCapacity float64 `json:"fuel_capacity"`
	TopSpeed     int     `json:"top_speed"`
	Seats        int     `json:"seats"`
}

// NewVehicle creates a new vehicle with default values
func NewVehicle(vtype, brand, model string) *Vehicle {
	return &Vehicle{
		ID:          generateID(vtype, brand, model),
		Brand:       brand,
		Model:       model,
		VType:       vtype,
		CreatedAt:   time.Now(),
		IsAvailable: true,
		Features:    []string{}, // Initialize empty slice
	}
}

// DisplayInfo prints detailed vehicle information
func (v *Vehicle) DisplayInfo() {
	fmt.Printf("┌─ %s %s %s ─┐\n", v.VType, v.Brand, v.Model)
	fmt.Printf("│ ID: %s\n", v.ID)
	fmt.Printf("│ Price: $%.2f\n", v.Price)
	fmt.Printf("│ Available: %s\n", boolToYesNo(v.IsAvailable))

	if len(v.Features) > 0 {
		fmt.Println("│ Features:")
		for _, feature := range v.Features {
			fmt.Printf("│   • %s\n", feature)
		}
	}

	fmt.Printf("│ Created: %s\n", v.CreatedAt.Format("2006-01-02 15:04"))
	fmt.Println("└─────────────────────────────┘")
}

// DisplaySummary prints a brief vehicle summary
func (v *Vehicle) DisplaySummary() {
	status := "✅"
	if !v.IsAvailable {
		status = "❌"
	}

	fmt.Printf("%s %s %s %s - $%.2f (%d features)\n",
		status, v.VType, v.Brand, v.Model, v.Price, len(v.Features))
}

// GetSummary returns a string summary of the vehicle
func (v *Vehicle) GetSummary() string {
	return fmt.Sprintf("%s %s %s ($%.2f)", v.VType, v.Brand, v.Model, v.Price)
}

// AddFeature adds a feature to the vehicle
func (v *Vehicle) AddFeature(feature string) {
	// Check if feature already exists
	for _, existing := range v.Features {
		if strings.EqualFold(existing, feature) {
			return // Don't add duplicates
		}
	}
	v.Features = append(v.Features, feature)
}

// AddFeatures adds multiple features to the vehicle
func (v *Vehicle) AddFeatures(features []string) {
	for _, feature := range features {
		v.AddFeature(feature)
	}
}

// RemoveFeature removes a feature from the vehicle
func (v *Vehicle) RemoveFeature(feature string) bool {
	for i, existing := range v.Features {
		if strings.EqualFold(existing, feature) {
			// Remove element at index i
			v.Features = append(v.Features[:i], v.Features[i+1:]...)
			return true
		}
	}
	return false
}

// HasFeature checks if vehicle has a specific feature
func (v *Vehicle) HasFeature(feature string) bool {
	for _, existing := range v.Features {
		if strings.EqualFold(existing, feature) {
			return true
		}
	}
	return false
}

// SetPrice sets the vehicle price with validation
func (v *Vehicle) SetPrice(price float64) error {
	if price < 0 {
		return fmt.Errorf("price cannot be negative: %.2f", price)
	}
	if price > 1000000 {
		return fmt.Errorf("price seems unrealistic: %.2f", price)
	}
	v.Price = price
	return nil
}

// CalculateDiscountedPrice calculates price after discount
func (v *Vehicle) CalculateDiscountedPrice(discountPercent float64) float64 {
	if discountPercent < 0 || discountPercent > 100 {
		return v.Price // Invalid discount, return original price
	}
	return v.Price * (1 - discountPercent/100)
}

// IsLuxury determines if this is a luxury vehicle based on price
func (v *Vehicle) IsLuxury() bool {
	return v.Price > 50000
}

// GetAgeInDays returns how many days since the vehicle was created
func (v *Vehicle) GetAgeInDays() int {
	return int(time.Since(v.CreatedAt).Hours() / 24)
}

// Clone creates a copy of the vehicle
func (v *Vehicle) Clone() *Vehicle {
	// Create new vehicle
	clone := *v

	// Deep copy the features slice
	clone.Features = make([]string, len(v.Features))
	copy(clone.Features, v.Features)

	// Generate new ID for the clone
	clone.ID = generateID(v.VType, v.Brand, v.Model+"-copy")

	return &clone
}

// String implements the Stringer interface for pretty printing
func (v *Vehicle) String() string {
	return fmt.Sprintf("Vehicle{ID: %s, Type: %s, Brand: %s, Model: %s, Price: $%.2f}",
		v.ID, v.VType, v.Brand, v.Model, v.Price)
}

// Helper functions

// generateID creates a unique ID for the vehicle
func generateID(vtype, brand, model string) string {
	timestamp := time.Now().Unix()
	return fmt.Sprintf("%s-%s-%s-%d",
		strings.ToUpper(vtype[:min(3, len(vtype))]),
		strings.ToUpper(brand[:min(3, len(brand))]),
		strings.ToUpper(model[:min(3, len(model))]),
		timestamp%10000) // Last 4 digits of timestamp
}

// boolToYesNo converts boolean to Yes/No string
func boolToYesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// min returns the minimum of two integers (Go 1.21+ has built-in min)
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
