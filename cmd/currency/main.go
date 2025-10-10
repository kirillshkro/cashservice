package main

import (
	"cashservice/internal/repository"
	"database/sql"
	"log"
)

func main() {
	db, err := sql.Open("sqlite3", "currency.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
	CREATE IF NOT EXISTS Currency (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type INTEGER NOT NULL,
    name TEXT,
    denominator INTEGER)`)
	if err != nil {
		log.Fatal(err)
	}

	currencyRepository := repository.NewCurrencyRepository(db)
	newCurrency := repository.Currency{
		Code:        "Fr",
		Type:        1,
		Name:        "Francais frank",
		Denominator: 100,
	}
	if err = currencyRepository.Create(&newCurrency); err != nil {
		log.Fatal(err)
	}

	log.Println("New currency in db with ID: ", newCurrency.Id)
}
