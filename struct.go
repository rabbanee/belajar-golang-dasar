package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "My name is", customer.Name)
}

func main() {
	var daffa Customer
	fmt.Println(daffa)

	daffa.Name = "Daffa"
	daffa.Address = "Indonesia"
	daffa.Age = 21
	fmt.Println(daffa)
	fmt.Println(daffa.Name)
	fmt.Println(daffa.Address)
	fmt.Println(daffa.Age)

	joko := Customer{
		Name:    "Joko",
		Address: "Indonesia",
		Age:     30,
	}
	fmt.Println(joko)

	budi := Customer{"Budi", "Indonesia", 30}
	fmt.Println(budi)

	budi.sayHello("Agus")
	daffa.sayHello("Agus")
	joko.sayHello("Agus")
}
