package repository

import (
	"database/sql"
	"fmt"
	"log"

	sq "github.com/Masterminds/squirrel"
	_ "github.com/mattn/go-sqlite3"
)

type KindCurrency int
type KindDenominator int

type Currency struct {
	Id          ID
	Code        string
	Type        KindCurrency
	Name        string
	Denominator KindDenominator
}

const (
	NoDivide KindDenominator = iota + 1
	Divide100 = 100 * (iota + 1) 
)

type currencyRepository struct {
	db *sql.DB
}

// GetAll implements CurrencyRepository.
func (r *currencyRepository) GetAll() ([]Currency, error) {
	result := make([]Currency, 0)
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Question)
	currencies := psql.Select("id", "curcode", "type", "name", "denominator").From("currency")
	sqlBody, args, err := currencies.ToSql()
	if err != nil {
		log.Println("Buid query error: ", err)
		return []Currency{}, err
	}
	rows, err := r.db.Query(sqlBody, args...)
	if err != nil {
		fmt.Printf("Query error: %+v\n", err)
		return []Currency{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var curr Currency
		rows.Scan(&curr.Id, &curr.Code, &curr.Type, &curr.Name, &curr.Denominator)
		result = append(result, curr)
	}

	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}

	return result, nil
}

func NewCurrencyRepository(db *sql.DB) CurrencyRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS currency (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	curcode TEXT,
    'type' INTEGER NOT NULL,
    'name' TEXT,
     denominator INTEGER
)`)
	if err != nil {
		panic(err)
	}
	return &currencyRepository{db: db}
}

func (r *currencyRepository) GetById(id ID) (Currency, error) {
	curr := Currency{}
	err := r.db.QueryRow("SELECT `id`, `curcode`, `type`, `name`, `denominator` FROM `currency` WHERE `id`=?", id).
		Scan(&curr.Id, &curr.Code, &curr.Type, &curr.Name, &curr.Denominator)
	if err != nil {
		return Currency{}, err
	}
	return curr, nil
}

func (r *currencyRepository) Create(Currency Currency) (ID, error) {
	result, err := r.db.Exec("INSERT INTO currency (curcode, type, name, denominator) VALUES (?, ?, ?, ?)",
		Currency.Code, Currency.Type, Currency.Name, Currency.Denominator)
	if err != nil {
		return 0, err
	}
	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	Currency.Id = ID(lastId)
	return Currency.Id, nil
}

func (r *currencyRepository) Update(Currency Currency) error {
	if _, err := r.db.Exec("UPDATE currency SET curcode = ?, type = ?, name = ?, denominator = ? WHERE id = ?",
		Currency.Code, Currency.Type, Currency.Name, Currency.Denominator, Currency.Id); err != nil {
		return err
	}
	return nil
}

func (r *currencyRepository) Delete(id ID) error {
	if _, err := r.db.Exec("DELETE FROM currency WHERE id = ?", id); err != nil {
		return err
	}
	return nil
}
