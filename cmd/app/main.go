package main

import (
	"github.com/xlsft/cc/internal/app"
	"github.com/xlsft/cc/internal/database"
)

func main() {
	database.InitializeDatabase()
	app.StartService()
}
