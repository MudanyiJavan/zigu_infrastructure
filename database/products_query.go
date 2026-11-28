package database

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Product_details struct {
	P_ID    string  `json:"p_id"`
	B_ID    string  `json:"b_id"`
	P_name  string  `json:"p_name"`
	Price   float64 `json:"price"`
	P_Image *string `json:"p_image"`
	Brand   string  `json:"brand"`
	Weight  int32   `json:"weight"`
}

func Products_insertion(p Product_details, dbpool *pgxpool.Pool) error {
	db_URL := "INSERT INTO products (p_id, b_id, p_name, price, p_image, brand, weight) VALUES ($1, $2, $3, $4, $5, $6, $7)"
	commandTag, err := dbpool.Exec(
		context.Background(), db_URL,
		p.P_ID, p.B_ID, p.P_name, p.Price, p.P_Image, p.Brand, p.Weight)
	if err != nil {
		log.Printf("create business: %v", err)
		return err
	}
	if commandTag.RowsAffected() != 1 {
		return errors.New("No row inserted")
	}
	return nil
}

// verified all product extractions worked successfully
type Products struct {
	P_ID    string  `json:"p_id"    db:"p_id"`
	P_name  string  `json:"p_name"  db:"p_name"`
	Price   float64 `json:"price"   db:"price"`
	P_Image string  `json:"p_image" db:"p_image"`
	Brand   string  `json:"brand"   db:"brand"`
	Weight  string  `json:"weight" db:"weight"`
}

func Products_extraction(bID string, dbpool *pgxpool.Pool) ([]Products, error) {
	const q = `SELECT p_id, p_name, price, p_image, brand, weight FROM products WHERE b_id = $1`

	rows, err := dbpool.Query(context.Background(), q, bID)
	if err != nil {
		return nil, err
	}

	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[Products])
	if err != nil {
		return nil, err
	}
	return data, nil
}

type Product struct {
	P_name  string  `json:"p_name"  db:"p_name"`
	Price   float64 `json:"price"   db:"price"`
	P_Image string  `json:"p_image" db:"p_image"`
	Brand   string  `json:"brand"   db:"brand"`
	Weight  string  `json:"weight" db:"weight"`
}

func ProductByID(pID string, dbpool *pgxpool.Pool) (Product, error) {
	const q = `SELECT p_name, price, p_image, brand, weight FROM products WHERE p_id = $1`

	rows, err := dbpool.Query(context.Background(), q, pID)
	if err != nil {
		return Product{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByName[Product])
}

type All_Products struct {
	P_ID    string  `json:"p_id"    db:"p_id"`	
	P_name  string  `json:"p_name"  db:"p_name"`
	Price   float64 `json:"price"   db:"price"`
	P_Image string  `json:"p_image" db:"p_image"`
	Brand   string  `json:"brand"   db:"brand"`
	Weight  string  `json:"weight" db:"weight"`
}

func All_Products_extraction(dbpool *pgxpool.Pool) ([]All_Products, error) {
	const q = `SELECT p_id, p_name, price, p_image, brand, weight
		FROM products`

	rows, err := dbpool.Query(context.Background(), q)
	if err != nil {
		return nil, err
	}

	data, err := pgx.CollectRows(rows, pgx.RowToStructByName[All_Products])
	if err != nil {
		return nil, err
	}
	return data, nil
}
