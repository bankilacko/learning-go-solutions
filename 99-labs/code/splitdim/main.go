package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"splitdim/pkg/api"
	kvstoredb "splitdim/pkg/db/kvstore"
	"splitdim/pkg/db/local"
)

// db holds the database used by the HTTP handlers.
var db api.DataLayer

// KVStoreMode selects the data layer implementation.
var KVStoreMode = "local"

// KVStoreAddr is the address of the external key-value store.
var KVStoreAddr = "localhost:8001"

// TransferHandler implements the money transfer API.
func TransferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var t api.Transfer
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	log.Printf("Transfer request: %+v", t)

	if err := db.Transfer(t); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// AccountListHandler returns the current balances.
func AccountListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Account list request")

	accountList, err := db.AccountList()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	data, err := json.Marshal(accountList)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ClearHandler returns the transfers needed to clear all debts.
func ClearHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Clear request")

	transfers, err := db.Clear()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	data, err := json.Marshal(transfers)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ResetHandler resets all account balances.
func ResetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Reset request")

	if err := db.Reset(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "API request failed: %s", err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if mode := os.Getenv("KVSTORE_MODE"); mode != "" {
		KVStoreMode = mode
	}
	if addr := os.Getenv("KVSTORE_ADDR"); addr != "" {
		KVStoreAddr = addr
	}

	switch KVStoreMode {
	case "kvstore":
		log.Printf("Using the kvstore datalayer at %q", KVStoreAddr)
		db = kvstoredb.NewDataLayer(KVStoreAddr)
	case "local":
		fallthrough
	default:
		log.Println("Using the local datalayer")
		db = local.NewDataLayer()
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})

	http.HandleFunc("/api/transfer", TransferHandler)
	http.HandleFunc("/api/accounts", AccountListHandler)
	http.HandleFunc("/api/clear", ClearHandler)
	http.HandleFunc("/api/reset", ResetHandler)

	log.Println("Server listening on http://:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
