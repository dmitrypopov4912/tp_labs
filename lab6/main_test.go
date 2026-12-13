package lab6

import (
	"errors"
	"testing"
)

func TestNewBankAccount(t *testing.T) {
	tests := []struct {
		name    string
		initial float64
		want    float64
		wantErr error
	}{
		{"zero", 0, 0, nil},
		{"positive", 100.5, 100.5, nil},
		{"negative", -1, 0, ErrInvalidBalance},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewBankAccountWithBalance("account 1", tt.initial)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, expected %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if account != nil {
					t.Fatal("expected no account when constructor fails")
				}
				return
			}
			if got := account.GetBalance(); got != tt.want {
				t.Errorf("balance = %v, expected %v", got, tt.want)
			}
		})
		t.Run("default balance", func(t *testing.T) {
			account := NewBankAccount("account 1")
			if got := account.GetBalance(); got != 0 {
				t.Errorf("balance = %v, expected 0", got)
			}
		})
	}
}

func TestBankAccountOperations(t *testing.T) {
	tests := []struct {
		name    string
		run     func(*BankAccount, float64) error
		amount  float64
		want    float64
		wantErr error
	}{
		{"deposit", (*BankAccount).Deposit, 25.5, 125.5, nil},
		{"deposit zero", (*BankAccount).Deposit, 0, 100, ErrInvalidAmount},
		{"deposit negative", (*BankAccount).Deposit, -5, 100, ErrInvalidAmount},
		{"withdraw", (*BankAccount).Withdraw, 40, 60, nil},
		{"withdraw full bal", (*BankAccount).Withdraw, 100, 0, nil},
		{"withdraw invalid amount", (*BankAccount).Withdraw, 101, 100, ErrInvalidAmount},
		{"withdraw zero", (*BankAccount).Withdraw, 0, 100, ErrInvalidAmount},
		{"withdraw negative", (*BankAccount).Withdraw, -5, 100, ErrInvalidAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc, err := NewBankAccountWithBalance("account 1", 100)
			if err != nil {
				t.Fatal(err)
			}
			err = tt.run(acc, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, expected %v", err, tt.wantErr)
			}
			if got := acc.GetBalance(); got != tt.want {
				t.Errorf("balance = %v, expected %v", got, tt.want)
			}
		})
	}
}

type mockAccountRepository struct {
	account *BankAccount
	err     error
}

func (m *mockAccountRepository) FindByNumber(number string) (*BankAccount, error) {
	return m.account, m.err
}

func TestBankServiceGetBalance(t *testing.T) {
	account, err := NewBankAccountWithBalance("account 1", 100)
	if err != nil {
		t.Fatal(err)
	}
	repositoryErr := errors.New("repository unavailable")
	tests := []struct {
		name    string
		account *BankAccount
		repoErr error
		want    float64
		wantErr error
	}{
		{"account found", account, nil, 100, nil},
		{"account not found", nil, nil, 0, ErrAccountNotFound},
		{"repository error", nil, repositoryErr, 0, repositoryErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockAccountRepository{account: tt.account, err: tt.repoErr}
			service := BankService{repository: repo}
			got, err := service.GetBalance("account 1")

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("balance = %v, want %v", got, tt.want)
			}
		})
	}
}
