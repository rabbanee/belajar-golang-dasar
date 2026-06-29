package main

import "fmt"

func main() {
	// var person map[string]string = map[string]string{}
	// person["name"] = "Daffa"
	// person["address"] = "Jakarta"

	person := map[string]string{
		"name":    "Daffa",
		"address": "Jakarta",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	// fmt.Println(person["salah"])

	book := make(map[string]string)
	book["title"] = "Buku Golang"
	book["author"] = "Daffa"
	book["ups"] = "salah"

	fmt.Println(book)

	delete(book, "ups")

	fmt.Println(book)
}
