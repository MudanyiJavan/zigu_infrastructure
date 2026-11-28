package database

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Business struct {
	ID                 string `json:"id"`
	OwnerID            string `json:"ownerid"`
	BName              string `json:"bname"`
	Operation_location string `json:"operation_location"`
	B_image            string `json:"b_image"`
	Service_contact    string `json:"service_contact"`
	Business_contact   string `json:"business_contact"`
}

// verified logic
func BusinessAccountCreation(o Business, dbpool *pgxpool.Pool) error {
	db_url := "INSERT INTO business (b_id, id, b_name, operation_location, b_image, service_cont, business_cont) VALUES ($1, $2, $3, $4, $5, $6, $7)"
	commandTag, err := dbpool.Exec(
		context.Background(),
		db_url,
		o.ID, o.OwnerID, o.BName, o.Operation_location, o.B_image, o.Service_contact, o.Business_contact)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() != 1 {
		return errors.New("No row inserted")
	}
	return nil
}

type Business_Data struct {
	ID                 string `json:"id"`
	BName              string `json:"bname"`
	Operation_location string `json:"operation_location"`
	B_image            string `json:"b_image"`
	Service_contact    string `json:"service_contact"`
	Business_contact   string `json:"business_contact"`
}

var ErrOwnerNotFound = errors.New("owner not found")

func BusinessData(id string, dbpool *pgxpool.Pool) ([]Business_Data, error) {
	db_URL := "select b_id, b_name, operation_location, b_image, service_cont, business_cont from business where id=$1"
	rows, err := dbpool.Query(context.Background(), db_URL, id)
	if err != nil {
		log.Printf("login error: %v", err)
		return nil, err
	}
	defer rows.Close()

	businesses := []Business_Data{}
	for rows.Next() {
		var b Business_Data
		if err := rows.Scan(&b.ID, &b.BName, &b.Operation_location, &b.B_image, &b.Service_contact, &b.Business_contact); err != nil {
			log.Printf("login error: %v", nil)
			return nil, err
		}
		businesses = append(businesses, b)
	}
	if err := rows.Err(); err != nil {
		log.Printf("login error: %v", err)
		return nil, err
	}
	return businesses, nil
}

type All_Business_DataStructure struct {
	B_ID               string `json:"b_id"`	
	BName              string `json:"bname"`
	Operation_location string `json:"operation_location"`
	B_image            string `json:"b_image"`
	Service_contact    string `json:"service_contact"`
	Business_contact   string `json:"business_contact"`
}

func All_Businesses(dbpool *pgxpool.Pool) ([]All_Business_DataStructure, error) {
	db_URL := "select b_id, b_name, operation_location, b_image, service_cont, business_cont from business"
	rows, err := dbpool.Query(context.Background(), db_URL)
	if err != nil {
		log.Printf("login error: %v", err)
		return nil, err
	}
	defer rows.Close()

	All_businesses := []All_Business_DataStructure{}
	for rows.Next() {
		var b All_Business_DataStructure
		if err := rows.Scan(&b.B_ID, &b.BName, &b.Operation_location, &b.B_image, &b.Service_contact, &b.Business_contact); err != nil {
			log.Printf("login error: %v", nil)
			return nil, err
		}
		All_businesses = append(All_businesses, b)
	}
	if err := rows.Err(); err != nil {
		log.Printf("login error: %v", err)
		return nil, err
	}
	return All_businesses, nil
}
