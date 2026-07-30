// Runnable Gin server exposing the UniRate routes.
//
//	UNIRATE_API_KEY=your-key go run ./examples/gin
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

	"github.com/gin-gonic/gin"

	unirategin "github.com/UniRate-API/unirate-go-web/gin"
)

func main() {
	key := os.Getenv("UNIRATE_API_KEY")
	if key == "" {
		log.Fatal("UNIRATE_API_KEY env var is required")
	}

	client := unirategin.New(key)

	r := gin.Default()
	unirategin.Register(r, client)

	log.Println("listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
