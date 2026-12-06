package main

import (
	_ "goravel/app/appkey"
	"goravel/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
