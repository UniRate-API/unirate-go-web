// Runnable Echo server exposing the UniRate routes.
//
//	UNIRATE_API_KEY=your-key go run ./examples/echo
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

	"github.com/labstack/echo/v4"

	unirateecho "github.com/UniRate-API/unirate-go-web/echo"
)

func main() {
	key := os.Getenv("UNIRATE_API_KEY")
	if key == "" {
		log.Fatal("UNIRATE_API_KEY env var is required")
	}

	client := unirateecho.New(key)

	e := echo.New()
	unirateecho.Register(e, client)

	log.Println("listening on :8080")
	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
