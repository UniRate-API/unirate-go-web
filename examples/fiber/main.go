// Runnable Fiber server exposing the UniRate routes.
//
//	UNIRATE_API_KEY=your-key go run ./examples/fiber
//
// Then:
//
//	curl 'http://localhost:8080/rate?from=USD&to=EUR'
//	curl 'http://localhost:8080/convert?from=USD&to=EUR&amount=100'
//	curl 'http://localhost:8080/currencies'
//	curl 'http://localhost:8080/vat?country=DE'
package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"

	uniratefiber "github.com/UniRate-API/unirate-go-web/fiber"
)

func main() {
	key := os.Getenv("UNIRATE_API_KEY")
	if key == "" {
		log.Fatal("UNIRATE_API_KEY env var is required")
	}

	client := uniratefiber.New(key)

	app := fiber.New()
	uniratefiber.Register(app, client)

	log.Println("listening on :8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal(err)
	}
}
