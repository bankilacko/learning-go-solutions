package kvstore

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	clientapi "kvstore/pkg/api"
	"kvstore/pkg/client"
	"resilient"

	"splitdim/pkg/api"
)

// kvstore implements the SplitDim data layer using a key-value store.
type kvstore struct {
	client.Client
}

// NewDataLayer creates a data layer backed by a key-value store.
func NewDataLayer(kvStoreAddr string) api.DataLayer {
	return &kvstore{
		Client: client.NewClient(kvStoreAddr),
	}
}

// setBalance updates a user's balance using the current stored version.
func (db *kvstore) setBalance(user string, amount int) error {
	vv, err := db.Get(user)
	if err != nil {
		return err
	}

	balance := 0
	if vv.Value != "" {
		balance, err = strconv.Atoi(vv.Value)
		if err != nil {
			return fmt.Errorf("invalid balance for %q: %w", user, err)
		}
	}

	vv.Value = strconv.Itoa(balance + amount)

	return db.Put(clientapi.VersionedKeyValue{
		Key:            user,
		VersionedValue: vv,
	})
}

var defaultBackoff = resilient.Backoff{
	Base:      50 * time.Millisecond,
	Cap:       500 * time.Millisecond,
	Jitter:    3,
	NumTrials: 4,
}

var rollbackBackoff = resilient.Backoff{
	Base:      10 * time.Millisecond,
	Cap:       100 * time.Millisecond,
	Jitter:    3,
	NumTrials: 10,
}

func (db *kvstore) setBalanceForUser(
	user string,
	amount int,
) resilient.Closure {
	return func() error {
		return db.setBalance(user, amount)
	}
}

// Transfer registers a transfer between two users.
func (db *kvstore) Transfer(t api.Transfer) error {
	if t.Sender == "" || t.Receiver == "" || t.Sender == t.Receiver {
		return fmt.Errorf("invalid transfer")
	}

	setSender := resilient.WithRetry(
		db.setBalanceForUser(t.Sender, t.Amount),
		defaultBackoff,
	)
	if err := setSender(); err != nil {
		return fmt.Errorf(
			"transfer: could not set balance for user %q: %w",
			t.Sender, err,
		)
	}

	setReceiver := resilient.WithRetry(
		db.setBalanceForUser(t.Receiver, -t.Amount),
		defaultBackoff,
	)
	if err := setReceiver(); err != nil {
		rollback := resilient.WithRetry(
			db.setBalanceForUser(t.Sender, -t.Amount),
			rollbackBackoff,
		)
		if rollbackErr := rollback(); rollbackErr != nil {
			return fmt.Errorf(
				"transfer failed for receiver %q: %w; rollback failed for sender %q: %v",
				t.Receiver, err, t.Sender, rollbackErr,
			)
		}

		return fmt.Errorf(
			"transfer: could not set balance for user %q: %w",
			t.Receiver, err,
		)
	}

	return nil
}

// AccountList returns all accounts and their current balances.
func (db *kvstore) AccountList() ([]api.Account, error) {
	values, err := db.List()
	if err != nil {
		return nil, err
	}

	accounts := make([]api.Account, 0, len(values))

	for _, value := range values {
		balance, err := strconv.Atoi(value.Value)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid balance for %q: %w", value.Key, err,
			)
		}

		accounts = append(accounts, api.Account{
			Holder:  value.Key,
			Balance: balance,
		})
	}

	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Holder < accounts[j].Holder
	})

	return accounts, nil
}

// Clear returns the transfers needed to settle all account balances.
func (db *kvstore) Clear() ([]api.Transfer, error) {
	values, err := db.List()
	if err != nil {
		return nil, err
	}

	accounts := make(map[string]int, len(values))
	sum := 0

	for _, value := range values {
		balance, err := strconv.Atoi(value.Value)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid balance for %q: %w", value.Key, err,
			)
		}

		accounts[value.Key] = balance
		sum += balance
	}

	if sum != 0 {
		return nil, fmt.Errorf(
			"inconsistent database: total balance is %d", sum,
		)
	}

	transfers := make([]api.Transfer, 0)

	for sender := range accounts {
		for accounts[sender] < 0 {
			found := false

			for receiver, receiverBalance := range accounts {
				if receiverBalance <= 0 {
					continue
				}

				amount := -accounts[sender]
				if receiverBalance < amount {
					amount = receiverBalance
				}

				transfers = append(transfers, api.Transfer{
					Sender:   sender,
					Receiver: receiver,
					Amount:   amount,
				})

				accounts[sender] += amount
				accounts[receiver] -= amount

				found = true
				break
			}

			if !found {
				return nil, fmt.Errorf(
					"could not find a creditor for debtor %q", sender,
				)
			}
		}
	}

	return transfers, nil
}

// Reset removes all key-value pairs.
func (db *kvstore) Reset() error {
	return db.Client.Reset()
}
