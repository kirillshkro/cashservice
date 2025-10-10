package repository

import (
	"database/sql"
	"log"
	"os/exec"
	"testing"
)

var (
	r   CurrencyRepository
	db  *sql.DB
	err error
)

func Test_currencyRepository_Create(t *testing.T) {
	setup()
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		Currency Currency
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.Currency = Currency{
				Code:        "FR",
				Type:        1,
				Name:        "Franc",
				Denominator: 100,
			}
			gotErr := r.Create(tt.Currency)
			if gotErr != nil {
				t.Errorf("Create() failed: %v", gotErr)
				return
			}
		})
	}
	tearDown()
}

func Test_CurrencyGetAll(t *testing.T) {
	setup()
	r.Create(Currency{
		Type:        1,
		Code:        "PS",
		Name:        "Pounds of sterlings",
		Denominator: 100,
	})
	r.Create(Currency{
		Type:        1,
		Code:        "RR",
		Name:        "Russian ruble",
		Denominator: 100,
	})
	r.Create(Currency{
		Type:        1,
		Code:        "SF",
		Name:        "Swiss frank",
		Denominator: 100,
	})
	currencies, err := r.GetAll()
	if err != nil {
		t.Errorf("Error: %+v\n", err)
		t.Fail()
	}
	if len(currencies) == 0 {
		t.Fatal(err)
	}
	tearDown()
}

func Test_CurrencyGetById(t *testing.T) {
	setup()
	r.Create(Currency{
		Type:        1,
		Code:        "PS",
		Name:        "Pounds of sterlings",
		Denominator: 100,
	})
	r.Create(Currency{
		Type:        1,
		Code:        "RR",
		Name:        "Russian ruble",
		Denominator: 100,
	})
	r.Create(Currency{
		Type:        1,
		Code:        "SF",
		Name:        "Swiss frank",
		Denominator: 100,
	})
	tearDown()
}

func Test_CurrencyUpdate(t *testing.T) {

}

func Test_CurrencyDelete(t *testing.T) {
	setup()
	err := r.Delete(2)
	if err != nil {
		t.Errorf("Error: %+v\n", err)
		t.Fail()
	}
	tearDown()
}

func setup() {
	db, err = sql.Open("sqlite3", "test.db")
	if err != nil {
		log.Panicln("General error: ", err)
	}
	r = NewCurrencyRepository(db)
}

func tearDown() {
	db.Close()
	exec.Command("/usr/bin/rm -f test.db").Run()
}
