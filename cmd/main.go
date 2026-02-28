package main

import "bonnet/api/internal"

func main() {
	app := internal.NewApp()
	app.Run()
}
