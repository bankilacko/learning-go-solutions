package local

import (
	"fmt"
	"sort"
	"sync"

	"splitdim/pkg/api"
)

// localDB is a simple implementation of the DataLayer API.
type localDB struct {
	// accounts maintains the balance for each user name.
	accounts map[string]int

	// The read-write mutex makes sure concurrent access is safe.
	mu sync.RWMutex
}

// NewDataLayer creates a new database of accounts.
func NewDataLayer() api.DataLayer {
	return &localDB{
		accounts: make(map[string]int),
	}
}

// Transfer processes a money transfer.
func (db *localDB) Transfer(t api.Transfer) error {
	if t.Sender == t.Receiver {
		return fmt.Errorf("sender and receiver must be different")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	if _, ok := db.accounts[t.Sender]; !ok {
		db.accounts[t.Sender] = 0
	}
	if _, ok := db.accounts[t.Receiver]; !ok {
		db.accounts[t.Receiver] = 0
	}

	db.accounts[t.Sender] += t.Amount
	db.accounts[t.Receiver] -= t.Amount

	return nil
}

// AccountList returns the current account of each user.
func (db *localDB) AccountList() ([]api.Account, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	ret := []api.Account{}

	for holder, balance := range db.accounts {
		ret = append(ret, api.Account{
			Holder:  holder,
			Balance: balance,
		})
	}

	sort.Slice(ret, func(i, j int) bool {
		return ret[i].Holder < ret[j].Holder
	})

	return ret, nil
}

// Clear returns the list of transfers needed to clear all debts.
func (db *localDB) Clear() ([]api.Transfer, error) {
	db.mu.RLock()

	// Check that the total balance is zero.
	sum := 0
	for _, balance := range db.accounts {
		sum += balance
	}
	if sum != 0 {
		db.mu.RUnlock()
		return nil, fmt.Errorf("inconsistent database: total balance is %d", sum)
	}

	// Copy the database so that we do not change real balances.
	tempAcc := make(map[string]int, len(db.accounts))
	for name, balance := range db.accounts {
		tempAcc[name] = balance
	}
	db.mu.RUnlock()

	transfers := make([]api.Transfer, 0)

	// Find debtors and match them with creditors.
	for sender := range tempAcc {
		for tempAcc[sender] < 0 {
			found := false

			for receiver, receiverBalance := range tempAcc {
				if receiverBalance <= 0 {
					continue
				}

				amount := -tempAcc[sender]
				if receiverBalance < amount {
					amount = receiverBalance
				}

				transfers = append(transfers, api.Transfer{
					Sender:   sender,
					Receiver: receiver,
					Amount:   amount,
				})

				tempAcc[sender] += amount
				tempAcc[receiver] -= amount
				found = true
				break
			}

			if !found {
				return nil, fmt.Errorf("could not find a creditor for debtor %q", sender)
			}
		}
	}

	return transfers, nil
}

// Reset sets all balances to zero.
func (db *localDB) Reset() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.accounts = make(map[string]int)

	return nil
}
