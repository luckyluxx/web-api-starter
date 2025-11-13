package main

import (
	"go-fiber-base-upgraded/internal/database"
	"go-fiber-base-upgraded/internal/route"
	"go-fiber-base-upgraded/pkg/logger"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func init() {
	if err := godotenv.Load(); err != nil {
		var log = logger.Default()
		log.Error("No .env file found")
	}
}

const gopherDraw = `
       ,_---~~~~~----._
_,,_,*^____      _____''*g*\"*,          Welcome to your app!
/ __/ /'     ^.  /      \ ^@q   f     /
[  @f | @))    |  | @))   l  0 _/    /
\'/   \~____ / __ \_____/    \      /
|           _l__l_           I     /
}          [______]           I   /
]            | | |            |
]             ~ ~             |
|                            |
|                           |`

func main() {
	app := fiber.New()
	// log := logger.Default()
	database.ConnectDb()

	goth.UseProviders(google.New(
		os.Getenv("GOOGLE_OAUTH_CLIENT_ID"),
		os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET"),
		os.Getenv("GOOGLE_OAUTH_REDIRECT_URI"),
	))

	route.SetupRoutes(app)

	log.Println(gopherDraw)

	port := os.Getenv("APP_PORT")

	log.Fatal(app.Listen(":" + port)) // immediate fatal on error return
}
