package main

type person struct {
	Name string
	Role string
}

var people = []person{
	{Name: "Alex", Role: "Maintainer"},
	{Name: "Sam", Role: "Contributor"},
	{Name: "Riley", Role: "Reader"},
}
