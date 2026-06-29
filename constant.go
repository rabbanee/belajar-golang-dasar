package main

import "fmt"

func main() {
	const (
		firstName string = "Daffa"
		lastName         = "Hanif"
	)

	fmt.Println(firstName)
	fmt.Println(lastName)

	//error
	//firstName = "Budi"
	//lastName = "Joko"
}
