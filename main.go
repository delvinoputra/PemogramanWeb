package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func main() {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Println("DATABASE_URL environment variable is not set")
	}

	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		var dbStatus = "disconnected"
		if dbUrl != "" {
			conn, err := pgx.Connect(context.Background(), dbUrl)
			if err == nil {
				defer conn.Close(context.Background())
				err = conn.Ping(context.Background())
				if err == nil {
					dbStatus = "connected"
				}
			} else {
				log.Printf("Unable to connect to database: %v\n", err)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": dbStatus,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	fmt.Printf("Starting server on port %s\n", port)
	r.Run(":" + port)
}
