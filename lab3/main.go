package main

import "fmt"

type Macbook struct {
	cores int
}

func (m Macbook) Name() string {
	return "MacBook"
}

func (m Macbook) GetCores() int {
	return m.cores
}

type Desktop struct {
	cores int
}

func (d Desktop) Name() string {
	return "Настольный ПК"
}

func (d Desktop) GetCores() int {
	return d.cores
}

type Computer interface {
	Name() string
	GetCores() int
}

// Singleton
type computerSettings struct {
	defaultCores int
}

var settings = &computerSettings{defaultCores: 12}

func GetComputerSettings() *computerSettings {
	return settings
}

// Factory method
type ComputerCreator interface {
	CreateComputer() Computer
}

type MacbookCreator struct{}

func (m MacbookCreator) CreateComputer() Computer {
	return Macbook{cores: 8}
}

type DesktopCreator struct{}

func (d DesktopCreator) CreateComputer() Computer {
	return Desktop{cores: GetComputerSettings().defaultCores}
}

func showComputer(c ComputerCreator) {
	comp := c.CreateComputer()
	fmt.Printf("В %q %d ядер\n", comp.Name(), comp.GetCores())
}

// Abstract factory
type Power interface {
	Description() string
}

type USB struct{}

func (u USB) Description() string {
	return "Type-C"
}

type ATX struct{}

func (a ATX) Description() string {
	return "ATX"
}

type ComputerFactory interface {
	CreateComputer() Computer
	CreatePower() Power
}

type MacbookFactory struct {
	MacbookCreator
}

func (m MacbookFactory) CreatePower() Power {
	return USB{}
}

type DesktopFactory struct {
	DesktopCreator
}

func (d DesktopFactory) CreatePower() Power {
	return ATX{}
}

func ShowKit(f ComputerFactory) {
	computer := f.CreateComputer()
	power := f.CreatePower()
	fmt.Printf("%s питается %s\n", computer.Name(), power.Description())
}

// Builder
type ComputerBuild struct {
	cores int
	ram   int
	ssd   int
}

type ComputerBuilder struct {
	computer ComputerBuild
}

func NewComputerBuilder() *ComputerBuilder {
	return &ComputerBuilder{
		computer: ComputerBuild{cores: GetComputerSettings().defaultCores},
	}
}

func (b *ComputerBuilder) WithCores(cores int) *ComputerBuilder {
	b.computer.cores = cores
	return b
}

func (b *ComputerBuilder) WithRAM(gb int) *ComputerBuilder {
	b.computer.ram = gb
	return b
}

func (b *ComputerBuilder) WithSSD(gb int) *ComputerBuilder {
	b.computer.ssd = gb
	return b
}

func (b *ComputerBuilder) Build() ComputerBuild {
	return b.computer
}

func main() {
	fmt.Println("Singleton")
	first := GetComputerSettings()
	second := GetComputerSettings()
	fmt.Printf("Ядер по умолчанию: %d, один экземпляр: %t\n", first.defaultCores, first == second)

	fmt.Println("Factory Method")
	showComputer(MacbookCreator{})
	showComputer(DesktopCreator{})

	fmt.Println("Abstract Factory")
	ShowKit(MacbookFactory{})
	ShowKit(DesktopFactory{})

	fmt.Println("Builder")
	computer := NewComputerBuilder().
		WithCores(8).
		WithRAM(16).
		WithSSD(512).
		Build()

	fmt.Printf("Ядер: %d, RAM: %d ГБ, SSD: %d ГБ\n", computer.cores, computer.ram, computer.ssd)
}
