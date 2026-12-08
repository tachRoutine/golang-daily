package main

import "fmt"

type Vehicle struct {
	Name string
}

type Toyota struct {
	Vehicle
	Model string
	Color string
}

func (v Vehicle) Describe() string { return "This car is called " + v.Name }
func (v *Vehicle) Rename(n string) { v.Name = n }

func (t Toyota) Describe() string { return "The car name is " + t.Vehicle.Name }
func main() {
	v := Vehicle{Name: "Toyota"}
	toyota := Toyota{Vehicle: v, Model: "hilux", Color: "black"}
	fmt.Println(toyota.Describe())
}
