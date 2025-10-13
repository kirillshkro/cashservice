package repository

import "time"

type ID int64
type DatabaseDate time.Time

type CurrencyRepository interface {
	Creator[Currency]
	Reader[Currency]
	Updater[Currency]
	Deleter
}

type TransactionRepository interface {
	Creator[Transaction]
	Reader[Transaction]
	Updater[Transaction]
	Deleter
}

type Creator[T any] interface {
	Create(item T) (ID, error)
}

type Reader[T any] interface {
	GetById(id ID) (T, error)
	GetAll() ([]T, error)
}

type Updater[T any] interface {
	Update(item T) error
}

type Deleter interface {
	Delete(id ID) error
}

func (d DatabaseDate) String() string {
	t := time.Time(d)
	return t.Format(time.RFC3339)
}
