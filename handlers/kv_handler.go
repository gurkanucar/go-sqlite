package handlers

import (
	"encoding/json"
	"fmt"
	"sqlitego/database"
	"sqlitego/models"

	"github.com/gofiber/fiber/v2"
)

// GetAllKeys retrieves all key-value pairs, optionally filtered by group
func GetAllKeys(c *fiber.Ctx) error {
	var kvPairs []models.KeyValue
	group := c.Query("group")

	query := database.DB
	if group != "" {
		query = query.Where("\"group\" = ?", group)
	}

	result := query.Find(&kvPairs)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch keys",
		})
	}

	// Convert to response format
	responses := make([]*models.KeyValueResponse, 0, len(kvPairs))
	for _, kv := range kvPairs {
		resp, err := kv.ToResponse()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("Failed to parse value for key '%s'", kv.Key),
			})
		}
		responses = append(responses, resp)
	}

	return c.JSON(fiber.Map{
		"data":  responses,
		"count": len(responses),
	})
}

// GetValue retrieves a value by key, optionally within a specific group
func GetValue(c *fiber.Ctx) error {
	key := c.Params("key")
	group := c.Query("group")
	var kv models.KeyValue

	query := database.DB.Where("key = ?", key)
	if group != "" {
		query = query.Where("\"group\" = ?", group)
	}

	result := query.First(&kv)
	if result.Error != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Key not found",
		})
	}

	resp, err := kv.ToResponse()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to parse value",
		})
	}

	return c.JSON(fiber.Map{
		"data": resp,
	})
}

// SetValue sets or updates a key-value pair
func SetValue(c *fiber.Ctx) error {
	req := new(models.SetKeyValueRequest)

	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate type
	validTypes := map[models.ValueType]bool{
		models.TypeString:  true,
		models.TypeInt:     true,
		models.TypeBoolean: true,
		models.TypeArray:   true,
		models.TypeJSON:    true,
	}

	if !validTypes[req.Type] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid type. Must be one of: string, int, boolean, array, json",
		})
	}

	// Convert value to string based on type
	var valueStr string
	var err error

	switch req.Type {
	case models.TypeString:
		// Ensure value is a string
		if str, ok := req.Value.(string); ok {
			valueStr = str
		} else {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be a string for type 'string'",
			})
		}
	case models.TypeInt:
		// Validate and convert int
		var intVal int
		switch v := req.Value.(type) {
		case float64:
			intVal = int(v)
		case int:
			intVal = v
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an integer for type 'int'",
			})
		}
		valueBytes, _ := json.Marshal(intVal)
		valueStr = string(valueBytes)
	case models.TypeBoolean:
		// Validate boolean
		if _, ok := req.Value.(bool); !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be a boolean for type 'boolean'",
			})
		}
		valueBytes, _ := json.Marshal(req.Value)
		valueStr = string(valueBytes)
	case models.TypeArray:
		// Validate array
		if _, ok := req.Value.([]interface{}); !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an array for type 'array'",
			})
		}
		valueBytes, err := json.Marshal(req.Value)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid array format",
			})
		}
		valueStr = string(valueBytes)
	case models.TypeJSON:
		// Validate JSON object
		if _, ok := req.Value.(map[string]interface{}); !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be a JSON object for type 'json'",
			})
		}
		valueBytes, err := json.Marshal(req.Value)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid JSON format",
			})
		}
		valueStr = string(valueBytes)
	}

	// Set default group if not provided
	group := req.Group
	if group == "" {
		group = "default"
	}

	// Check if key already exists in the same group
	var existingKV models.KeyValue
	result := database.DB.Where("key = ? AND \"group\" = ?", req.Key, group).First(&existingKV)

	if result.Error == nil {
		// Key exists in this group, update it
		existingKV.Value = valueStr
		existingKV.Type = req.Type
		database.DB.Save(&existingKV)

		resp, err := existingKV.ToResponse()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to parse value",
			})
		}

		return c.JSON(fiber.Map{
			"message": "Key updated successfully",
			"data":    resp,
		})
	}

	// Key doesn't exist in this group, create new
	kv := models.KeyValue{
		Key:   req.Key,
		Value: valueStr,
		Type:  req.Type,
		Group: group,
	}

	result = database.DB.Create(&kv)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to set key-value pair",
		})
	}

	resp, err := kv.ToResponse()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to parse value",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Key created successfully",
		"data":    resp,
	})
}

// DeleteKey deletes a key-value pair by key, optionally within a specific group
func DeleteKey(c *fiber.Ctx) error {
	key := c.Params("key")
	group := c.Query("group")

	query := database.DB.Where("key = ?", key)
	if group != "" {
		query = query.Where("\"group\" = ?", group)
	}

	var kv models.KeyValue
	result := query.First(&kv)
	if result.Error != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Key not found",
		})
	}

	database.DB.Delete(&kv)

	return c.JSON(fiber.Map{
		"message": "Key deleted successfully",
	})
}

// ListKeys retrieves all keys (without values), optionally filtered by group
func ListKeys(c *fiber.Ctx) error {
	var kvPairs []models.KeyValue
	group := c.Query("group")

	query := database.DB.Select("key", "type", "\"group\"")
	if group != "" {
		query = query.Where("\"group\" = ?", group)
	}

	result := query.Find(&kvPairs)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch keys",
		})
	}

	keys := make([]map[string]interface{}, 0, len(kvPairs))
	for _, kv := range kvPairs {
		keys = append(keys, map[string]interface{}{
			"key":   kv.Key,
			"type":  kv.Type,
			"group": kv.Group,
		})
	}

	return c.JSON(fiber.Map{
		"data":  keys,
		"count": len(keys),
	})
}

// GetByGroup retrieves all key-value pairs in a specific group
func GetByGroup(c *fiber.Ctx) error {
	group := c.Params("group")
	var kvPairs []models.KeyValue

	result := database.DB.Where("\"group\" = ?", group).Find(&kvPairs)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch keys for group",
		})
	}

	// Convert to response format
	responses := make([]*models.KeyValueResponse, 0, len(kvPairs))
	for _, kv := range kvPairs {
		resp, err := kv.ToResponse()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("Failed to parse value for key '%s'", kv.Key),
			})
		}
		responses = append(responses, resp)
	}

	return c.JSON(fiber.Map{
		"group": group,
		"data":  responses,
		"count": len(responses),
	})
}

// ListGroups retrieves all unique group names
func ListGroups(c *fiber.Ctx) error {
	var groups []string

	result := database.DB.Model(&models.KeyValue{}).Distinct().Pluck("\"group\"", &groups)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch groups",
		})
	}

	return c.JSON(fiber.Map{
		"data":  groups,
		"count": len(groups),
	})
}

// DeleteGroup deletes all key-value pairs in a group
func DeleteGroup(c *fiber.Ctx) error {
	group := c.Params("group")

	result := database.DB.Where("\"group\" = ?", group).Delete(&models.KeyValue{})
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete group",
		})
	}

	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Group not found",
		})
	}

	return c.JSON(fiber.Map{
		"message": fmt.Sprintf("Group '%s' deleted successfully (%d keys)", group, result.RowsAffected),
		"deleted": result.RowsAffected,
	})
}
