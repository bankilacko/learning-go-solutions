package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"splitdim/pkg/api"
	kvstoredb "splitdim/pkg/db/kvstore"
	"splitdim/pkg/db/local"
)

// db holds the database used by the HTTP handlers.
var db api.DataLayer

// KVStoreMode selects the data layer implementation.
var KVStoreMode = "local"

// KVStoreAddr is the address of the external key-value store.
var KVStoreAddr = "localhost:8081"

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

	modeDefault := os.Getenv("KVSTORE_MODE")
	if modeDefault == "" {
		modeDefault = "local"
	}

	addrDefault := os.Getenv("KVSTORE_ADDR")
	if addrDefault == "" {
		addrDefault = "localhost:8081"
	}

	modeFlag := flag.String("mode", modeDefault, "data-layer mode")
	addrFlag := flag.String("addr", addrDefault, "key-value store address")
	flag.Parse()

	KVStoreMode = *modeFlag
	KVStoreAddr = *addrFlag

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
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: http.DefaultServeMux,
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	log.Println("Server listening on http://:8080")

	select {
	case sig := <-sigChan:
		log.Printf("Received signal %s, shutting down gracefully", sig)

	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Error closing HTTP server: %v", closeErr)
		}
	}

	if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("HTTP server error during shutdown: %v", err)
	}
}
