package database

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BusinessOwner struct {
	ID         string  `json:"id"`
	FName      string  `json:"fname"`
	Contact1   string  `json:"contact1"`
	Contact2   *string `json:"contact2"`
	Email      *string `json:"email"`
	PImage     *string `json:"p_image"`
	NationalID int64   `json:"national_id"`
	Password   string  `json:"password"`
}

// iserting business owner credentials into the database
func BusinessOwner_AccountCreation(o BusinessOwner, dbpool *pgxpool.Pool) error {
	commandTag, err := dbpool.Exec(
		context.Background(),
		"INSERT INTO business_owner (id, full_name, contact1, contact2, email, p_image, national_id, password) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
		o.ID, o.FName, o.Contact1, o.Contact2, o.Email, o.PImage, o.NationalID, o.Password)
	if err != nil {

		return err
	}
	if commandTag.RowsAffected() != 1 {
		return errors.New("No row inserted")
	}
	return nil
}

type LoginDetails struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

//verified working
func BussinessOwnerLogin(ow LoginDetails, dbpool *pgxpool.Pool) (string, error) {
	var id string
	var password string
	db_URL := "select id, password from business_owner where email=($1)"
	err := dbpool.QueryRow(context.Background(), db_URL, ow.Email).Scan(&id, &password) //database result

	if err != nil {
		log.Printf("login error: %v", err)
		return "", err
	}
	if password != ow.Password {
		return "msg", nil
	}
	return id, nil
}

type OwnerDetails struct {
	FName      string `json:"fname"`
	Contact1   string `json:"contact1"`
	Contact2   string `json:"contact2"`
	Email      string `json:"email"`
	PImage     string `json:"p_image"`
	NationalID int64  `json:"national_id"`
}

func BusinessOwnerDetails(id string, dbpool *pgxpool.Pool) (OwnerDetails, error) {
	var Details OwnerDetails
	db_URL := "select full_name, contact1, contact2, email, p_image, national_id from business_owner where id=$1"
	err := dbpool.QueryRow(context.Background(), db_URL, id).Scan(
		&Details.FName, &Details.Contact1, &Details.Contact2, &Details.Email, &Details.PImage, &Details.NationalID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return OwnerDetails{}, ErrOwnerNotFound
	}
	if err != nil {
		return OwnerDetails{}, err
	}
	return Details, nil
}
