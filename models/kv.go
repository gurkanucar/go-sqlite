package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ValueType represents the type of value stored
type ValueType string

const (
	TypeString      ValueType = "string"
	TypeInt         ValueType = "int"
	TypeDouble      ValueType = "double"
	TypeBoolean     ValueType = "boolean"
	TypeArray       ValueType = "array"       // Generic array (mixed types)
	TypeIntArray    ValueType = "int_array"    // Array of integers
	TypeDoubleArray ValueType = "double_array" // Array of doubles
	TypeStringArray ValueType = "string_array" // Array of strings
	TypeBoolArray   ValueType = "bool_array"   // Array of booleans
	TypeJSON        ValueType = "json"
)

// KeyValue represents a key-value pair in the database
type KeyValue struct {
	ID        uint           `gorm:"primarykey" json:"-"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Key       string         `json:"key" gorm:"uniqueIndex:idx_key_group;not null"`
	Value     string         `json:"value" gorm:"type:text"`
	Type      ValueType      `json:"type" gorm:"not null"`
	Group     string         `json:"group" gorm:"uniqueIndex:idx_key_group;index;default:default"`
}

// SetKeyValueRequest represents the request body for setting a key-value pair
type SetKeyValueRequest struct {
	Key   string      `json:"key" validate:"required"`
	Value interface{} `json:"value" validate:"required"`
	Type  ValueType   `json:"type" validate:"required"`
	Group string      `json:"group"`
}

// KeyValueResponse represents the response with parsed value
type KeyValueResponse struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
	Type  ValueType   `json:"type"`
	Group string      `json:"group"`
}

// ParseValue converts the stored string value to its actual type
func (kv *KeyValue) ParseValue() (interface{}, error) {
	switch kv.Type {
	case TypeString:
		return kv.Value, nil
	case TypeInt:
		var val int
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeDouble:
		var val float64
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeBoolean:
		var val bool
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeArray:
		var val []interface{}
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeIntArray:
		var val []int
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeDoubleArray:
		var val []float64
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeStringArray:
		var val []string
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeBoolArray:
		var val []bool
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeJSON:
		var val map[string]interface{}
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	default:
		return kv.Value, nil
	}
}

// ToResponse converts KeyValue to KeyValueResponse with parsed value
func (kv *KeyValue) ToResponse() (*KeyValueResponse, error) {
	parsedValue, err := kv.ParseValue()
	if err != nil {
		return nil, err
	}

	return &KeyValueResponse{
		Key:   kv.Key,
		Value: parsedValue,
		Type:  kv.Type,
		Group: kv.Group,
	}, nil
}
