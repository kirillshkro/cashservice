package repository

type ID int64

type CurrencyRepository interface {
	Create(Currency Currency) (ID, error)
	GetById(id ID) (*Currency, error)
	GetAll() ([]Currency, error)
	Update(Currency Currency) error
	Delete(id ID) error
}
