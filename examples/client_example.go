package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const baseURL = "http://localhost:3000/api/v1/kv"

// SetKeyValueRequest represents the request to set a key-value pair
type SetKeyValueRequest struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
	Type  string      `json:"type"`
}

// KeyValueResponse represents the API response
type KeyValueResponse struct {
	Data struct {
		ID        uint        `json:"id"`
		CreatedAt string      `json:"created_at"`
		UpdatedAt string      `json:"updated_at"`
		Key       string      `json:"key"`
		Value     interface{} `json:"value"`
		Type      string      `json:"type"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

// SetValue stores a key-value pair
func SetValue(key string, value interface{}, valueType string) error {
	req := SetKeyValueRequest{
		Key:   key,
		Value: value,
		Type:  valueType,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(baseURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result KeyValueResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	fmt.Printf("✓ Set %s = %v (type: %s)\n", result.Data.Key, result.Data.Value, result.Data.Type)
	return nil
}

// GetValue retrieves a value by key
func GetValue(key string) (interface{}, error) {
	resp, err := http.Get(baseURL + "/" + key)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	var result KeyValueResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Data.Value, nil
}

// DeleteValue deletes a key-value pair
func DeleteValue(key string) error {
	req, err := http.NewRequest("DELETE", baseURL+"/"+key, nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to delete key: %s", key)
	}

	fmt.Printf("✓ Deleted key: %s\n", key)
	return nil
}

func main() {
	fmt.Println("Key-Value Store Client Example")
	fmt.Println("================================\n")

	// Store different types of values
	fmt.Println("1. Storing values...")
	if err := SetValue("app_name", "My Awesome App", "string"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("max_connections", 100, "int"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("debug_mode", true, "boolean"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("allowed_hosts", []string{"localhost", "example.com"}, "array"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	config := map[string]interface{}{
		"database": map[string]interface{}{
			"host":     "localhost",
			"port":     5432,
			"name":     "mydb",
			"ssl_mode": "disable",
		},
		"cache": map[string]interface{}{
			"enabled": true,
			"ttl":     3600,
		},
	}
	if err := SetValue("config", config, "json"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n2. Retrieving values...")

	if val, err := GetValue("app_name"); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✓ app_name = %v\n", val)
	}

	if val, err := GetValue("max_connections"); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✓ max_connections = %.0f\n", val)
	}

	if val, err := GetValue("debug_mode"); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✓ debug_mode = %v\n", val)
	}

	if val, err := GetValue("allowed_hosts"); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✓ allowed_hosts = %v\n", val)
	}

	if val, err := GetValue("config"); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✓ config = %v\n", val)
	}

	fmt.Println("\n3. Deleting a value...")
	if err := DeleteValue("debug_mode"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n4. Trying to get deleted value...")
	if _, err := GetValue("debug_mode"); err != nil {
		fmt.Printf("✓ Expected error: %v\n", err)
	}

	fmt.Println("\n================================")
	fmt.Println("Example completed!")
}
