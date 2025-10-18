package repository

import (
	"database/sql"
	"log"
)

type Transaction struct {
	Id          ID
	Currencies  []Currency
	Date        DatabaseDate
	Description string
}

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	NewCurrencyRepository(db)
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS MoneyTransaction ()
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date TEXT,
			description TEXT,
			FOREIGN KEY (id) REFERENCES currency(id) 
			ON DELETE CASCADE
			ON UPDATE CASCADE)`)
	if err != nil {
		panic(err)
	}
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(transaction Transaction) (ID, error) {
	result, err := r.db.Exec(`
		INSERT INTO transaction (id, date, description) VALUES (?, ?, ?)`,
		transaction.Id,
		transaction.Date,
		transaction.Description)
	if err != nil {
		log.Printf("Error: %+v\n", err)
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error: %+v\n", err)
		return 0, err
	}
	transaction.Id = ID(id)
	return transaction.Id, nil
}

func (r *transactionRepository) Update(transaction Transaction) error {
	if _, err := r.db.Exec(`
		UPDATE transaction SET id = ?, date = ?, description = ? WHERE id = ?`,
		transaction.Id,
		transaction.Date,
		transaction.Description,
		transaction.Id); err != nil {
		return err
	}
	return nil
}

func (r *transactionRepository) Delete(id ID) error {
	if _, err := r.db.Exec(`
		DELETE FROM transaction WHERE id = ?`,
		id); err != nil {
		return err
	}
	return nil
}

func (r *transactionRepository) GetById(id ID) (Transaction, error) {
	transaction := Transaction{}
	if id == 0 {
		return Transaction{}, nil
	}
	rows, err := r.db.Query(`
		SELECT id, date, description FROM transaction WHERE id = ?`,
		id)
	if err != nil {
		if err == sql.ErrNoRows {
			return Transaction{}, nil
		} else {
			return Transaction{}, err
		}
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&transaction.Id,
			&transaction.Date,
			&transaction.Description); err != nil {
			return Transaction{}, err
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("Error: %+v\n", err)
		return Transaction{}, err
	}
	return transaction, nil
}

func (r *transactionRepository) GetAll() ([]Transaction, error) {
	var (
		transactions []Transaction
	)
	result, err := r.db.Query(`
		SELECT id, date, description FROM transaction`)
	if err != nil {
		return nil, err
	}
	defer result.Close()
	for result.Next() {
		transaction := Transaction{}
		if err := result.Scan(&transaction.Id,
			&transaction.Date,
			&transaction.Description); err != nil {
			return []Transaction{}, err
		}
		if err := result.Err(); err != nil {
			log.Printf("Error: %+v\n", err)
			return []Transaction{}, err
		}
		transactions = append(transactions, transaction)
	}
	return transactions, nil
}
