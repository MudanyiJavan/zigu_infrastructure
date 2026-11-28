package endpoints

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/main/database"
	"github.com/main/modules"
)

func BusinessOwnerDetails(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieValue, err := c.Cookie("session_token") // same name the login handler sets
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "not logged in"})
			return
		}

		ownerID, err := modules.TokenValidation(cookieValue)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid or expired session"})
			return
		}
		//database querying
		details, err := database.BusinessOwnerDetails(ownerID, dbpool)
		if err != nil {
			if errors.Is(err, database.ErrOwnerNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"message": "owner not found"})
				return
			}
			log.Printf("owner details: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "something went wrong"})
			return
		}
		c.JSON(http.StatusOK, details)

	}
}

type All_Business_DataStructure struct {
	B_ID               string `json:"b_id"`
	ID                 string `json:"id"`
	BName              string `json:"bname"`
	Operation_location string `json:"operation_location"`
	B_image            string `json:"b_image"`
	Service_contact    string `json:"service_contact"`
	Business_contact   string `json:"business_contact"`
}

func BusinessDetails(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		//database interaction
		businesses_details, err := database.All_Businesses(dbpool)
		if err != nil {
			if errors.Is(err, database.ErrOwnerNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"message": "Business not found"})
				return
			}
			log.Printf("owner details: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "something went wrong"})
			return
		}
		businesses_slice := make([]All_Business_DataStructure, 0, len(businesses_details))
		for _, b := range businesses_details {
			businesses_slice = append(businesses_slice, All_Business_DataStructure{
				B_ID:               b.B_ID,
				BName:              b.BName,
				Operation_location: b.Operation_location,
				B_image:            b.B_image,
				Service_contact:    b.Service_contact,
				Business_contact:   b.Business_contact,
			})
		}
		c.JSON(http.StatusOK, businesses_slice)
	}
}

type All_Products struct {
	P_ID    string  `json:"p_id"    db:"p_id"`
	P_name  string  `json:"p_name"  db:"p_name"`
	Price   float64 `json:"price"   db:"price"`
	P_Image string  `json:"p_image" db:"p_image"`
	Brand   string  `json:"brand"   db:"brand"`
	Weight  string  `json:"weight" db:"weight"`
}

func All_products(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		products_data, err := database.All_Products_extraction(dbpool)
		if err != nil {
			if errors.Is(err, database.ErrOwnerNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"message": "products not found"})
				return
			}
			log.Printf("owner details: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "something went wrong"})
			return
		}
		products_slice := make([]All_Products, 0, len(products_data))
		for _, p := range products_data {
			products_slice = append(products_slice, All_Products{
				P_ID:    p.P_ID,
				P_name:  p.P_name,
				Price:   p.Price,
				P_Image: p.P_Image,
				Brand:   p.Brand,
				Weight:  p.Weight,
			})
		}
		c.JSON(http.StatusOK, products_slice)
	}
}

func Orders(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {

	}
}
func OrderProducts(c *gin.Context) {

}
