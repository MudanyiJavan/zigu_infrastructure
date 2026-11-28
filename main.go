package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/main/endpoints"
)

func main() {
	_ = godotenv.Load()

	//pgxpool.New doesn’t actually connect to the database right away.
	//It only parses the string and sets up the pool.
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL")) //pool connections
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
	}
	//The first real query would then fail. To test the connection, call dbpool.Ping(ctx).
	//defer runs Close() when the surrounding function returns, which releases all connections.
	defer dbpool.Close()

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		// 1. MUST match your exact React server URL (Do NOT use "*")
		AllowOrigins:  []string{"http://localhost:5173", "http://localhost:3000", "http://localhost:63516"},
		AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
		// 2. MUST be set to true so browsers allow sending HttpOnly cookies
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	router.POST("/zigu/business", endpoints.BusinessOwnerAccountCreation(dbpool))//business account creation
	router.POST("/zigu/login", endpoints.BusinessOwnerLogin(dbpool)) //business owner account login
	router.POST("/zigu/bussiness_account", endpoints.BusinessAccountCreation(dbpool))
	router.POST("/zigu/business/productsInsertion", endpoints.ProductsInsertion(dbpool))
	router.POST("/zigu/business/products", endpoints.BusinessProducts(dbpool))
	router.POST("/zigu/business/product", endpoints.Product(dbpool))
	router.GET("/zigu", endpoints.BusinessOwnerDetails(dbpool))
	router.GET("/zigi/business", endpoints.BusinessDetails(dbpool))
	router.GET("/zigu/products", endpoints.All_products(dbpool))

	router.Run("localhost:8080")
}
