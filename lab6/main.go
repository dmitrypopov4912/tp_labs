package lab6

import "errors"

var (
	ErrInvalidBalance  = errors.New("invalid balance")
	ErrInvalidAmount   = errors.New("amount must be positive or amount must be bigger than balance")
	ErrAccountNotFound = errors.New("account not found")
)

type BankAccount struct {
	numb string
	bal  float64
}

func NewBankAccount(number string) *BankAccount {
	return &BankAccount{numb: number}
}

func NewBankAccountWithBalance(numb string, balance float64) (*BankAccount, error) {
	if balance < 0 {
		return nil, ErrInvalidBalance
	}
	account := NewBankAccount(numb)
	account.bal = balance
	return account, nil
}
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.bal += amount
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > a.bal {
		return ErrInvalidAmount
	}
	a.bal -= amount
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.bal
}

type AccountRepository interface {
	FindByNumber(numb string) (*BankAccount, error)
}

type BankService struct {
	repository AccountRepository
}

func (s BankService) GetBalance(numb string) (float64, error) {
	account, err := s.repository.FindByNumber(numb)
	if err != nil {
		return 0, err
	}
	if account == nil {
		return 0, ErrAccountNotFound
	}
	return account.GetBalance(), nil
}
