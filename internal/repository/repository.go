package repository

type ID int

type CurrencyRepository interface {
	Create(Currency *Currency) error
	GetById(id ID) (*Currency, error)
	GetAll() ([]Currency, error)
	Update(Currency *Currency) error
	Delete(id ID) error
}
