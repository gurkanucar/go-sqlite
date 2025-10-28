package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ValueType represents the type of value stored
type ValueType string

const (
	TypeString  ValueType = "string"
	TypeInt     ValueType = "int"
	TypeBoolean ValueType = "boolean"
	TypeArray   ValueType = "array"
	TypeJSON    ValueType = "json"
)

// KeyValue represents a key-value pair in the database
type KeyValue struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Key       string         `json:"key" gorm:"uniqueIndex;not null"`
	Value     string         `json:"value" gorm:"type:text"`
	Type      ValueType      `json:"type" gorm:"not null"`
}

// SetKeyValueRequest represents the request body for setting a key-value pair
type SetKeyValueRequest struct {
	Key   string      `json:"key" validate:"required"`
	Value interface{} `json:"value" validate:"required"`
	Type  ValueType   `json:"type" validate:"required"`
}

// KeyValueResponse represents the response with parsed value
type KeyValueResponse struct {
	ID        uint        `json:"id"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	Type      ValueType   `json:"type"`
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
	case TypeBoolean:
		var val bool
		err := json.Unmarshal([]byte(kv.Value), &val)
		return val, err
	case TypeArray:
		var val []interface{}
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
		ID:        kv.ID,
		CreatedAt: kv.CreatedAt,
		UpdatedAt: kv.UpdatedAt,
		Key:       kv.Key,
		Value:     parsedValue,
		Type:      kv.Type,
	}, nil
}
