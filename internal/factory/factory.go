package factory

import (
	"fmt"
	"go-learning-factory/internal/models"
	"strings"
)

// VehicleFactory defines the interface for creating vehicles
type VehicleFactory interface {
	CreateVehicle(brand, model string) *models.Vehicle
	GetVehicleType() string
}

// CarFactory creates car vehicles
type CarFactory struct{}

func (f *CarFactory) CreateVehicle(brand, model string) *models.Vehicle {
	car := models.NewVehicle("Car", brand, model)
	car.SetPrice(25000) // Default car price
	car.AddFeatures([]string{"Air Conditioning", "Power Windows", "Radio"})
	return car
}

func (f *CarFactory) GetVehicleType() string {
	return "Car"
}

// TruckFactory creates truck vehicles
type TruckFactory struct{}

func (f *TruckFactory) CreateVehicle(brand, model string) *models.Vehicle {
	truck := models.NewVehicle("Truck", brand, model)
	truck.SetPrice(45000) // Default truck price
	truck.AddFeatures([]string{"Cargo Bed", "Towing Package", "4WD"})
	return truck
}

func (f *TruckFactory) GetVehicleType() string {
	return "Truck"
}

// MotorcycleFactory creates motorcycle vehicles
type MotorcycleFactory struct{}

func (f *MotorcycleFactory) CreateVehicle(brand, model string) *models.Vehicle {
	motorcycle := models.NewVehicle("Motorcycle", brand, model)
	motorcycle.SetPrice(15000) // Default motorcycle price
	motorcycle.AddFeatures([]string{"Helmet Storage", "Sport Mode", "LED Lights"})
	return motorcycle
}

func (f *MotorcycleFactory) GetVehicleType() string {
	return "Motorcycle"
}

// SUVFactory creates SUV vehicles
type SUVFactory struct{}

func (f *SUVFactory) CreateVehicle(brand, model string) *models.Vehicle {
	suv := models.NewVehicle("SUV", brand, model)
	suv.SetPrice(55000) // Default SUV price
	suv.AddFeatures([]string{"All-Wheel Drive", "Third Row Seating", "Panoramic Sunroof", "Navigation"})
	return suv
}

func (f *SUVFactory) GetVehicleType() string {
	return "SUV"
}

// GetFactory returns the appropriate factory for the given vehicle type
func GetFactory(vehicleType string) (VehicleFactory, error) {
	switch strings.ToLower(vehicleType) {
	case "car":
		return &CarFactory{}, nil
	case "truck":
		return &TruckFactory{}, nil
	case "motorcycle":
		return &MotorcycleFactory{}, nil
	case "suv":
		return &SUVFactory{}, nil
	default:
		return nil, fmt.Errorf("unknown vehicle type: %s", vehicleType)
	}
}

// CreateVehicle is a convenience function that creates a vehicle using the factory pattern
func CreateVehicle(vehicleType, brand, model string) *models.Vehicle {
	factory, err := GetFactory(vehicleType)
	if err != nil {
		// Return a generic vehicle if factory not found
		vehicle := models.NewVehicle(vehicleType, brand, model)
		vehicle.SetPrice(20000) // Default price
		return vehicle
	}
	return factory.CreateVehicle(brand, model)
}

// CreateVehicleWithValidation creates a vehicle with input validation
func CreateVehicleWithValidation(vehicleType, brand, model string) (*models.Vehicle, error) {
	if strings.TrimSpace(vehicleType) == "" {
		return nil, fmt.Errorf("vehicle type cannot be empty")
	}
	if strings.TrimSpace(brand) == "" {
		return nil, fmt.Errorf("brand cannot be empty")
	}
	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("model cannot be empty")
	}

	factory, err := GetFactory(vehicleType)
	if err != nil {
		return nil, err
	}

	return factory.CreateVehicle(brand, model), nil
}

// CreateVehicleByBudget creates a vehicle based on budget constraints
func CreateVehicleByBudget(budget float64, preferredBrand string) *models.Vehicle {
	var factory VehicleFactory
	var vehicleType string

	switch {
	case budget >= 50000:
		factory = &SUVFactory{}
		vehicleType = "SUV"
	case budget >= 40000:
		factory = &TruckFactory{}
		vehicleType = "Truck"
	case budget >= 20000:
		factory = &CarFactory{}
		vehicleType = "Car"
	default:
		factory = &MotorcycleFactory{}
		vehicleType = "Motorcycle"
	}

	// Use preferred brand or default based on vehicle type
	brand := preferredBrand
	if brand == "AutoBrand" {
		switch vehicleType {
		case "SUV":
			brand = "BMW"
		case "Truck":
			brand = "Ford"
		case "Car":
			brand = "Toyota"
		default:
			brand = "Honda"
		}
	}

	vehicle := factory.CreateVehicle(brand, "Budget-"+vehicleType)
	
	// Adjust price to fit budget
	if vehicle.Price > budget {
		vehicle.SetPrice(budget * 0.9) // Set to 90% of budget
	}

	return vehicle
}