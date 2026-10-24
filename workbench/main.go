package main

import "github.com/gorazana/package-skeleton/workbench/bootstrap"

func main() {
	app := bootstrap.Boot()
	app.Start()
}
