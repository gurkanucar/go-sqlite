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
	Group string      `json:"group,omitempty"`
}

// KeyValueResponse represents the API response
type KeyValueResponse struct {
	Data struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
		Type  string      `json:"type"`
		Group string      `json:"group"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

// SetValue stores a key-value pair
func SetValue(key string, value interface{}, valueType string, group string) error {
	req := SetKeyValueRequest{
		Key:   key,
		Value: value,
		Type:  valueType,
		Group: group,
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

	fmt.Printf("✓ Set %s = %v (type: %s, group: %s)\n", result.Data.Key, result.Data.Value, result.Data.Type, result.Data.Group)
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
	fmt.Println("Key-Value Store Client Example with Groups")
	fmt.Println("===========================================\n")

	// Store different types of values in default group
	fmt.Println("1. Storing values in default group...")
	if err := SetValue("app_name", "My Awesome App", "string", ""); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("max_connections", 100, "int", ""); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("debug_mode", true, "boolean", ""); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	// Store values in specific groups
	fmt.Println("\n2. Storing database configuration in 'database' group...")
	if err := SetValue("host", "localhost", "string", "database"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("port", 5432, "int", "database"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("name", "mydb", "string", "database"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n3. Storing Redis configuration in 'redis' group...")
	if err := SetValue("host", "redis-server", "string", "redis"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("port", 6379, "int", "redis"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n4. Storing feature flags in 'features' group...")
	if err := SetValue("new_ui", true, "boolean", "features"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if err := SetValue("allowed_hosts", []string{"localhost", "example.com"}, "array", "features"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n5. Retrieving values...")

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

	fmt.Println("\n6. Notice: Same key 'host' exists in multiple groups!")
	fmt.Println("This demonstrates namespace isolation with groups.")

	fmt.Println("\n===========================================")
	fmt.Println("Example completed!")
	fmt.Println("Try running: curl http://localhost:3000/api/v1/groups/")
	fmt.Println("to see all groups created.")
}
