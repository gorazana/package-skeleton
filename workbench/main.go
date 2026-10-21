package main

import "github.com/elcomware/goravel-package-skeleton/workbench/bootstrap"

func main() {
	app := bootstrap.Boot()
	app.Start()
}
