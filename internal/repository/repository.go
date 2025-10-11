package repository

type ID int64

type CurrencyRepository interface {
	Creator[Currency]
	Reader[Currency]
	Update(Currency Currency) error
	Deleter
}

type TransactionRepository interface {
	
}

type Creator [T any] interface {
	Create(item T) (ID, error)
}

type Reader [T any] interface {
	GetById(id ID) (T, error)
	GetAll() ([]T, error)
}

type Deleter interface {
	Delete(id ID) error
}
