package endpoints

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/main/database"
	"github.com/main/modules"
	"golang.org/x/crypto/bcrypt"
)

// Gin simplifies many coding tasks associated with building web applications, including web services.
type Owner struct {
	FName      string  `json:"fname"`
	Contact1   string  `json:"contact1"`
	Contact2   *string `json:"contact2"`
	Email      *string `json:"email"`
	PImage     *string `json:"p_image"`
	NationalID int64   `json:"national_id"`
	Password   string  `json:"password" binding:"required,min=8,max=72"`
}

// businessowner account
func BusinessOwnerAccountCreation(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var StoreOwner Owner
		// Call BindJSON to bind the received JSON to
		if err := c.BindJSON(&StoreOwner); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		//hashing password
		hash, err := bcrypt.GenerateFromPassword([]byte(StoreOwner.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
			return
		}

		//id generation
		UserID := modules.ID(StoreOwner.FName)

		// map request -> database type
		BusinessPerson := database.BusinessOwner{
			ID:         UserID,
			FName:      StoreOwner.FName,
			Contact1:   StoreOwner.Contact1,
			Contact2:   StoreOwner.Contact2,
			Email:      StoreOwner.Email,
			PImage:     StoreOwner.PImage,
			NationalID: StoreOwner.NationalID,
			Password:   string(hash),
		}
		//database
		err = database.BusinessOwner_AccountCreation(BusinessPerson, dbpool)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
			return
		}

		//generate jwt token
		token, err := modules.TokenGeneration(UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
			return
		}
		//set cookie
		c.SetCookie(
			"business_owner_token", // Cookie name
			token,                  // Cookie value
			3600*24,                // MaxAge in seconds (e.g., 24 hours)
			"/",                    // Path (available to the entire site)
			"",                     // Domain (blank defaults to the current host)
			true,                   // Secure (set to true for HTTPS in production)
			true,                   // HttpOnly (blocks client-side JavaScript access)
		)
		c.JSON(http.StatusCreated, gin.H{"id": UserID})
	}
}

// verified and working business owner login and get all there business data
// Business owner login
type LoginDetails struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// struct to be added to slice for json response of all business under logged business owner
type OwnerBusinessData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func BusinessOwnerLogin(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var ownerlogins LoginDetails
		//owner credentials
		if err := c.BindJSON(&ownerlogins); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		logins := database.LoginDetails{
			Email:    ownerlogins.Email,
			Password: ownerlogins.Password,
		}

		bizOwner_ID, err := database.BussinessOwnerLogin(logins, dbpool) // database->businessOwner_Logic->
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "incorrect email or password"})
			return
		}
		if bizOwner_ID == "msg" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "incorrect email or password"})
			return
		}

		//generate jwt token
		token, err := modules.TokenGeneration(bizOwner_ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
			return
		}
		//set cookie
		c.SetCookie(
			"business_owner_token", // Cookie name
			token,                  // Cookie value
			3600*24,                // MaxAge in seconds (e.g., 24 hours)
			"/",                    // Path (available to the entire site)
			"",                     // Domain (blank defaults to the current host)
			true,                   // Secure (set to true for HTTPS in production)
			true,                   // HttpOnly (blocks client-side JavaScript access)
		)
		//slice of all business under the loggged owner
		//var businesses_slice []OwnerBusinessData
		db_businesses_data, err := database.BusinessData(bizOwner_ID, dbpool)
		if err != nil {
			log.Printf("BusinessData error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not load businesses"})
			return
		}
		log.Printf("owner id=%q, businesses found=%d", bizOwner_ID, len(db_businesses_data))
		businesses_slice := make([]OwnerBusinessData, 0, len(db_businesses_data))
		for _, b := range db_businesses_data {
			businesses_slice = append(businesses_slice, OwnerBusinessData{
				ID:   b.ID,
				Name: b.BName,
			})
		}

		c.JSON(http.StatusCreated, gin.H{"clientbusiness": businesses_slice})
	}
}

// verified logic Business account creation
type business_Account_creation struct {
	BName              string `json:"bname"`
	Operation_location string `json:"operation_location"`
	B_image            string `json:"b_image"`
	Service_contact    string `json:"service_contact"`
	Business_contact   string `json:"business_contact"`
}

func BusinessAccountCreation(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		//cookie confirmation
		cookieValue, err := c.Cookie("business_owner_token") // same name the login handler sets
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "not logged in"})
			return
		}

		ownerID, err := modules.TokenValidation(cookieValue)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid or expired session"})
			return
		}
		//client data
		var business business_Account_creation
		if err := c.ShouldBindJSON(&business); err != nil {
			log.Printf("login error: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
			return
		}

		businessID := uuid.NewString() // github.com/google/uuid
		//generate jwt token
		token, err := modules.TokenGeneration(businessID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
			return
		}
		data := database.Business{
			ID:                 businessID,
			OwnerID:            ownerID,
			BName:              business.BName,
			Operation_location: business.Operation_location,
			B_image:            business.B_image,
			Service_contact:    business.Service_contact,
			Business_contact:   business.Business_contact,
		}

		if err := database.BusinessAccountCreation(data, dbpool); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique violation
				c.JSON(http.StatusConflict, gin.H{"message": "a business with these details already exists"})
				return
			}
			log.Printf("create business: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not create business"})
			return
		}
		//set cookie
		c.SetCookie(
			"business_token", // Cookie name
			token,            // Cookie value
			3600*24,          // MaxAge in seconds (e.g., 24 hours)
			"/",              // Path (available to the entire site)
			"",               // Domain (blank defaults to the current host)
			true,             // Secure (set to true for HTTPS in production)
			true,             // HttpOnly (blocks client-side JavaScript access)
		)
		c.JSON(http.StatusCreated, gin.H{"id": businessID, "message": "account created successfully"})
	}
}

// verified and working products insertion
type product struct {
	B_ID    string  `json:"b_id"`
	P_name  string  `json:"p_name"`
	Price   float64 `json:"price"`
	P_Image *string `json:"p_image"`
	Brand   string  `json:"brand"`
	Weight  int32   `json:"weight"`
}

func ProductsInsertion(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var product_struct product
		cookieValue, err := c.Cookie("business_owner_token") // same name the login handler sets
		if err != nil {
			log.Printf("BusinessData error: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"message": "not logged in"})
			return
		}
		//token validation
		business_ownerID, err := modules.TokenValidation(cookieValue)
		if err != nil {
			log.Printf("BusinessData error: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid or expired session"})
			return
		}
		log.Printf("BusinessData error: %v", business_ownerID)

		// clients data
		if err := c.ShouldBindJSON(&product_struct); err != nil {
			log.Printf("login error: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
			return
		}
		productID := uuid.NewString()
		product_db := database.Product_details{
			P_ID:    productID,
			B_ID:    product_struct.B_ID,
			P_name:  product_struct.P_name,
			Price:   product_struct.Price,
			P_Image: product_struct.P_Image,
			Brand:   product_struct.Brand,
			Weight:  product_struct.Weight,
		}
		log.Printf("product name: %v", product_struct.P_name)
		//call database function to insert data into database and get product id
		if err := database.Products_insertion(product_db, dbpool); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique violation
				c.JSON(http.StatusConflict, gin.H{"message": "a product with these details already exists"})
				return
			}
			log.Printf("create business: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "could not create product"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": productID, "message": "product created successfully"})

	}
}

// all product extraction worked successfully
type BusinessProductsSruct struct {
	P_ID    string  `json:"p_id"`
	P_name  string  `json:"p_name"`
	Price   float64 `json:"price"`
	P_Image string  `json:"p_image"`
	Brand   string  `json:"brand"`
	Weight  string  `json:"weight"`
}
type businessID struct {
	ID string `json:"id"`
}

func BusinessProducts(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieValue, err := c.Cookie("business_owner_token") // same name the login handler sets
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "not logged in"})
			return
		}
		ownerID, err := modules.TokenValidation(cookieValue)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid or expired session"})
			return
		}
		log.Printf("owner details: %v", ownerID)

		var businessID businessID
		if err := c.BindJSON(&businessID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		// database
		details, err := database.Products_extraction(businessID.ID, dbpool)
		if err != nil {
			log.Printf("owner details: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "something went wrong"})
			return
		}

		products_slice := make([]BusinessProductsSruct, 0, len(details))
		for _, b := range details {
			products_slice = append(products_slice, BusinessProductsSruct{
				P_ID:    b.P_ID,
				P_name:  b.P_name,
				Price:   b.Price,
				P_Image: b.P_Image,
				Brand:   b.Brand,
				Weight:  b.Weight,
			})
		}
		c.JSON(http.StatusCreated, gin.H{"clientbusiness": products_slice})
	}
}

// business single product
type ProductStruct struct {
	P_name  string  `json:"p_name"  db:"p_name"`
	Price   float64 `json:"price"   db:"price"`
	P_Image string  `json:"p_image" db:"p_image"`
	Brand   string  `json:"brand"   db:"brand"`
	Weight  string  `json:"weight" db:"weight"`
}
type ProductID struct {
	ID string `json:"id"`
}

func Product(dbpool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var productID ProductID
		if err := c.BindJSON(&productID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		// database
		db_productDetails, err := database.ProductByID(productID.ID, dbpool)
		if err != nil {
			log.Printf("Error during product extraction: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "something went wrong"})
			return
		}
		productdata := ProductStruct{
			P_name:  db_productDetails.P_name,
			Price:   db_productDetails.Price,
			P_Image: db_productDetails.P_Image,
			Brand:   db_productDetails.Brand,
			Weight:  db_productDetails.Weight,
		}
		c.JSON(http.StatusCreated, gin.H{"product data": productdata})
	}
}
