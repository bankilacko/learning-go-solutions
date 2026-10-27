package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"kvstore/pkg/api"
)

type client struct {
	url string
}

// NewClient creates a client for the key-value store at addr.
func NewClient(addr string) Client {
	return &client{url: "http://" + addr}
}

// Get returns the value and version stored for the given key.
func (c *client) Get(key string) (api.VersionedValue, error) {
	uri, err := url.Parse(c.url + "/api/get")
	if err != nil {
		return api.VersionedValue{}, err
	}

	q := uri.Query()
	q.Set("id", key)
	uri.RawQuery = q.Encode()

	resp, err := http.Get(uri.String())
	if err != nil {
		return api.VersionedValue{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return api.VersionedValue{}, fmt.Errorf(
			"GET /api/get: unexpected status %s", resp.Status,
		)
	}

	var value api.VersionedValue
	if err := json.NewDecoder(resp.Body).Decode(&value); err != nil {
		return api.VersionedValue{}, err
	}

	return value, nil
}

// Put inserts a key-value pair using the specified version.
func (c *client) Put(vkv api.VersionedKeyValue) error {
	data, err := json.Marshal(vkv)
	if err != nil {
		return err
	}

	resp, err := http.Post(
		c.url+"/api/put",
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("POST /api/put: unexpected status %s", resp.Status)
	}

	return nil
}

// List returns all stored key-value pairs.
func (c *client) List() ([]api.VersionedKeyValue, error) {
	resp, err := http.Get(c.url + "/api/list")
	if err != nil {
		return []api.VersionedKeyValue{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []api.VersionedKeyValue{}, fmt.Errorf(
			"GET /api/list: unexpected status %s", resp.Status,
		)
	}

	var values []api.VersionedKeyValue
	if err := json.NewDecoder(resp.Body).Decode(&values); err != nil {
		return []api.VersionedKeyValue{}, err
	}

	return values, nil
}

// Reset removes all key-value pairs.
func (c *client) Reset() error {
	resp, err := http.Get(c.url + "/api/reset")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET /api/reset: unexpected status %s", resp.Status)
	}

	return nil
}
