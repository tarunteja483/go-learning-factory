# Go Learning Factory 

A comprehensive tutorial demonstrating the **Factory Method Pattern** in Go through a vehicle creation system.

## What You'll Learn

- **Factory Method Pattern** fundamentals
- Creating extensible object creation systems
- Interface-based design in Go
- Clean code architecture principles

## Project Overview

This project simulates a vehicle dealership system where different types of vehicles (Cars, Trucks, Motorcycles, SUVs) are created using the Factory Method pattern. Each vehicle type has its own factory with specific default configurations.

## 📁 Project Structure

```
go-learning-factory/
├── cmd/app/
│   └── main.go              # Demo application
├── internal/
│   ├── models/
│   │   └── vehicles.go      # Vehicle model and methods
│   └── factory/
│       └── factory.go       # Factory pattern implementation
├── pkg/utils/
│   └── currency.go          # Utility functions
├── go.mod
└── README.md
```

## How It Works

### The Factory Pattern Implementation

#### 1. Factory Interface
```go
type VehicleFactory interface {
    CreateVehicle(brand, model string) *models.Vehicle
    GetVehicleType() string
}
```

#### 2. Concrete Factories
Each vehicle type has its own factory:
- **CarFactory**: Creates cars with air conditioning, power windows, radio
- **TruckFactory**: Creates trucks with cargo bed, towing package, 4WD
- **MotorcycleFactory**: Creates motorcycles with helmet storage, sport mode
- **SUVFactory**: Creates SUVs with AWD, third-row seating, sunroof

#### 3. Factory Selection
```go
factory, err := GetFactory("car")
vehicle := factory.CreateVehicle("Toyota", "Camry")
```

## Running the Demo

```bash
# Clone the repository
git clone <repository-url>
cd go-learning-factory

# Run the demo
go run cmd/app/main.go
```

### Sample Output
```
Welcome to Go Learning Factory
==============================
Basic factory Demo
✅ Car Toyota Camry - $25000.00 (3 features)
✅ Truck Ford F-150 - $45000.00 (3 features)
✅ Motorcycle Honda CBR600 - $15000.00 (3 features)
✅ SUV BMW X5 - $55000.00 (4 features)

Advanced Factory with Validation:
Car Tesla Model 3 ($25000.00)
Expected error: vehicle type cannot be empty
Expected error: brand cannot be empty

Budget-Based Factory:
Budget $60,000.00 → BMW SUV (55,000.00)
Budget $35,000.00 → Toyota Car (25,000.00)
```

## Factory Pattern Benefits

### **Extensibility**
Adding a new vehicle type is simple:
```go
type ElectricCarFactory struct{}

func (f *ElectricCarFactory) CreateVehicle(brand, model string) *models.Vehicle {
    car := models.NewVehicle("Electric Car", brand, model)
    car.SetPrice(45000)
    car.AddFeatures([]string{"Battery Pack", "Regenerative Braking"})
    return car
}
```

### **Single Responsibility**
Each factory is responsible for creating only one type of vehicle.

### **Loose Coupling**
Client code doesn't depend on concrete vehicle creation logic.

### **Consistent Interface**
All factories implement the same interface, ensuring consistency.

## Key Components Explained

### Vehicle Model (`internal/models/vehicles.go`)
- Core `Vehicle` struct with properties and methods
- Rich functionality: features management, pricing, display methods
- Business logic encapsulated in the model

### Factory System (`internal/factory/factory.go`)
- **Interface**: `VehicleFactory` defines the contract
- **Concrete Factories**: One for each vehicle type
- **Factory Registry**: `GetFactory()` returns appropriate factory
- **Convenience Methods**: Simplified creation functions
- **Validation**: Input validation with error handling

### Demo Application (`cmd/app/main.go`)
Three demonstration scenarios:
1. **Basic Factory**: Simple vehicle creation
2. **Advanced Factory**: With validation and error handling
3. **Budget Factory**: Vehicle selection based on budget

## Learning Objectives

After exploring this code, you'll understand:

1. **When to use Factory Pattern**
   - Multiple related types need creation
   - Complex creation logic varies by type
   - System needs to be extensible

2. **How to implement Factory Pattern in Go**
   - Interface-based design
   - Concrete factory implementations
   - Factory registration and selection

3. **Best Practices**
   - Consistent naming conventions
   - Error handling strategies
   - Separation of concerns

## Extending the System

Want to add a new vehicle type? Follow these steps:

1. **Create Factory**:
```go
type BoatFactory struct{}

func (f *BoatFactory) CreateVehicle(brand, model string) *models.Vehicle {
    boat := models.NewVehicle("Boat", brand, model)
    boat.SetPrice(75000)
    boat.AddFeatures([]string{"Marine Engine", "Navigation System", "Life Jackets"})
    return boat
}

func (f *BoatFactory) GetVehicleType() string {
    return "Boat"
}
```

2. **Register in GetFactory()**:
```go
case "boat":
    return &BoatFactory{}, nil
```

3. **Test it**:
```go
boat := factory.CreateVehicle("boat", "Yamaha", "WaveRunner")
```

## Why Go's Composition Over Java's Inheritance 🆚

### The Marriage Analogy 💍

**Java Inheritance** = "Choose your parent and stick with it forever"
```java
// Java - You're stuck with your inheritance hierarchy
class Vehicle { /* base functionality */ }
class Car extends Vehicle { /* car-specific */ }
class ElectricCar extends Car { /* now tied to Car forever */ }

// Problem: What if ElectricCar needs Boat features too?
// You can't inherit from multiple parents!
```

**Go Composition** = "Add or remove capabilities as needed"
```go
// Go - Mix and match capabilities freely
type Vehicle struct {
    Engine    EngineCapability
    Navigation NavigationCapability  
    Entertainment EntertainmentCapability
}

// Want an amphibious vehicle? Just compose what you need!
type AmphibiousVehicle struct {
    LandCapabilities  VehicleCapability
    WaterCapabilities BoatCapability
}
```

### Real-World Comparison

#### Java Inheritance Problems
```java
// Rigid hierarchy - hard to change
abstract class Vehicle {
    abstract void start();
}

class Car extends Vehicle {
    void start() { /* car start logic */ }
    void openTrunk() { /* only cars have trunks */ }
}

class SportsCar extends Car {
    // Problem: SportsCar MUST have a trunk (inherited from Car)
    // But what if it's a convertible with no trunk?
    void openTrunk() { 
        throw new UnsupportedOperationException("No trunk!");
    }
}
```

#### ✅ Go Composition Solution
```go
// Flexible composition - change anytime
type Vehicle struct {
    ID       string
    Engine   Engine
    Features []Feature  // Add/remove features dynamically
}

type Feature interface {
    GetName() string
    IsAvailable() bool
}

type TrunkFeature struct{ HasTrunk bool }
type ConvertibleFeature struct{ IsConvertible bool }

// Create exactly what you need
sportsCarWithTrunk := Vehicle{
    Features: []Feature{
        TrunkFeature{HasTrunk: true},
        ConvertibleFeature{IsConvertible: false},
    },
}

convertibleNoCargo := Vehicle{
    Features: []Feature{
        ConvertibleFeature{IsConvertible: true},
        // No trunk feature - no problem!
    },
}
```

### Why Composition is Go's Only Way

#### 1. **No Class Inheritance in Go**
```go
// Go doesn't have classes or inheritance
// This is INTENTIONAL design choice

// Instead: Embed types for code reuse
type Engine struct {
    Horsepower int
    FuelType   string
}

type Vehicle struct {
    Engine  // Embedded type - gets Engine's fields/methods
    Brand   string
    Model   string
}
```

#### 2. **Interface-Based Polymorphism**
```go
// Polymorphism through interfaces, not inheritance
type Starter interface {
    Start() error
}

type CarEngine struct{}
func (c CarEngine) Start() error { return nil }

type BoatEngine struct{}
func (b BoatEngine) Start() error { return nil }

// Both satisfy Starter interface without inheritance
func StartVehicle(s Starter) {
    s.Start()  // Works with any type implementing Start()
}
```

### Practical Benefits in Our Factory

```go
// Our Vehicle struct uses composition
type Vehicle struct {
    ID          string
    Brand       string
    Model       string
    VType       string
    Price       float64
    Features    []string  // ← Composition: dynamic feature list
    CreatedAt   time.Time
    IsAvailable bool
}

// Easy to modify at runtime
vehicle.AddFeature("GPS Navigation")      // Add feature
vehicle.RemoveFeature("Manual Transmission") // Remove feature

// Versus Java inheritance - features would be hardcoded in class hierarchy
```

### The "Choose Your Parent" Problem Solved

#### Java Problem:
```java
class FlyingCar extends Car {
    // But what if it also needs Plane capabilities?
    // Can't extend both Car AND Plane!
}
```

#### Go Solution:
```go
type FlyingCar struct {
    LandVehicle Vehicle
    Aircraft    Plane
    // Compose both capabilities!
}

func (fc FlyingCar) Drive() { fc.LandVehicle.Start() }
func (fc FlyingCar) Fly()   { fc.Aircraft.Takeoff() }
```

### Key Takeaways

| Aspect | Java Inheritance | Go Composition |
|--------|-----------------|----------------|
| **Flexibility** | Fixed at compile time | Change at runtime |
| **Relationships** | "IS-A" (rigid) | "HAS-A" (flexible) |
| **Multiple Inheritance** | Not supported | Natural via composition |
| **Testing** | Hard to mock inheritance | Easy to mock interfaces |
| **Coupling** | Tight (parent-child) | Loose (interface-based) |

### Real Factory Example Enhancement

```go
// Enhance our factory with composition
type VehicleCapability interface {
    GetCapabilities() []string
}

type LandCapability struct{}
func (l LandCapability) GetCapabilities() []string {
    return []string{"Road Travel", "Highway Speed"}
}

type WaterCapability struct{}
func (w WaterCapability) GetCapabilities() []string {
    return []string{"Water Travel", "Floating"}
}

// Amphibious vehicle factory using composition
type AmphibiousFactory struct{}

func (f *AmphibiousFactory) CreateVehicle(brand, model string) *models.Vehicle {
    vehicle := models.NewVehicle("Amphibious", brand, model)
    
    // Compose capabilities
    landCap := LandCapability{}
    waterCap := WaterCapability{}
    
    allFeatures := append(landCap.GetCapabilities(), waterCap.GetCapabilities()...)
    vehicle.AddFeatures(allFeatures)
    
    return vehicle
}
```

**Bottom Line**: Go's composition approach gives you the flexibility to "change your mind" about object capabilities, while inheritance locks you into decisions made at class design time.

## Design Principles Demonstrated

- **Open/Closed Principle**: Open for extension, closed for modification
- **Single Responsibility**: Each factory has one job
- **Dependency Inversion**: Depend on abstractions, not concretions
- **Interface Segregation**: Clean, focused interfaces
- **Composition over Inheritance**: Flexible object design

## Contributing

Feel free to extend this example with:
- New vehicle types
- Additional factory methods
- Enhanced validation
- More complex business rules

## Further Reading

- [Factory Method Pattern](https://refactoring.guru/design-patterns/factory-method)
- [Go Interfaces](https://golang.org/doc/effective_go.html#interfaces)
- [Design Patterns in Go](https://github.com/tmrts/go-patterns)

---

*This project serves as a practical introduction to the Factory Method pattern in Go. Happy coding!*