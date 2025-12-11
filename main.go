package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
		// Define a simple handler
	r := gin.Default()

	r.GET(
		"/", func(c *gin.Context) {
			time.Sleep(1 * time.Second)
			fmt.Printf("Context: %+v\n", c.Request.Context())
			c.String(http.StatusOK, "Hello, World!")
		},
	)

	r.GET(
		"/v1/health", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		},
	)

	// Start the server on port 8080
	port := ":8080"
	if err := r.Run(port); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}

