package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// FormatCurrency formats a float64 as a currency string with commas
func FormatCurrency(amount float64) string {
	// Convert to string with 2 decimal places
	str := fmt.Sprintf("%.2f", amount)
	
	// Split into integer and decimal parts
	parts := strings.Split(str, ".")
	intPart := parts[0]
	decPart := parts[1]
	
	// Add commas to integer part
	if len(intPart) <= 3 {
		return intPart + "." + decPart
	}
	
	// Add commas from right to left
	var result strings.Builder
	for i, char := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			result.WriteString(",")
		}
		result.WriteRune(char)
	}
	
	return result.String() + "." + decPart
}

// IsValidBudget checks if a budget is within reasonable limits
func IsValidBudget(budget float64) bool {
	return budget > 0 && budget <= 1000000 // Between $1 and $1M
}

// ParseCurrency parses a currency string and returns the float64 value
func ParseCurrency(currencyStr string) (float64, error) {
	// Remove currency symbols and commas
	cleaned := strings.ReplaceAll(currencyStr, ",", "")
	cleaned = strings.ReplaceAll(cleaned, "$", "")
	cleaned = strings.TrimSpace(cleaned)
	
	return strconv.ParseFloat(cleaned, 64)
}