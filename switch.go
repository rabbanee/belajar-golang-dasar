package main

func main() {
	var name = "Daffa"
	switch name {
	case "Daffa":
		println("Hello Daffa")
	case "Budi":
		println("Hello Budi")
	case "Joko":
		println("Hello Joko")
	default:
		println("Hi, Boleh Kenalan?")
	}

	// length := len(name)
	switch length := len(name); length > 5 {
	case true:
		println("Nama terlalu panjang")
	case false:
		println("Nama sudah benar")
	}

	name = "RabbaneeRabbanee"
	length := len(name)
	switch {
	case length > 10:
		println("Nama terlalu panjang")
	case length > 5:
		println("Nama lumayan panjang")
	default:
		println("Nama sudah benar")
	}
}
