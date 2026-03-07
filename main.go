package main

import (
	"net/http"
	"rate-limiter/middleware"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func main() {
	r := gin.Default()

	// 5 req/min, limpa IPs inativos após 5 minutos
	limitedRL := middleware.NewRateLimiter(rate.Every(12*time.Second), 5, 5*time.Minute)

	// 2 req/min, limpa IPs inativos após 5 minutos
	strictRL := middleware.NewRateLimiter(rate.Every(30*time.Second), 2, 5*time.Minute)

	r.GET("/free", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "This route has no limit, request away!",
		})
	})

	limited := r.Group("/limited")
	limited.Use(limitedRL.Middleware())
	{
		limited.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Limited route — 5 requests per minute.",
			})
		})
	}

	strict := r.Group("/strict")
	strict.Use(strictRL.Middleware())
	{
		strict.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Strict route — 2 requests per minute.",
			})
		})
	}

	r.Run(":8080")
}
