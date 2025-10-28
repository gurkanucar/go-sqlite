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
		models.TypeString:      true,
		models.TypeInt:         true,
		models.TypeDouble:      true,
		models.TypeBoolean:     true,
		models.TypeArray:       true,
		models.TypeIntArray:    true,
		models.TypeDoubleArray: true,
		models.TypeStringArray: true,
		models.TypeBoolArray:   true,
		models.TypeJSON:        true,
	}

	if !validTypes[req.Type] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid type. Must be one of: string, int, double, boolean, array, int_array, double_array, string_array, bool_array, json",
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
	case models.TypeDouble:
		// Validate and convert double/float
		var doubleVal float64
		switch v := req.Value.(type) {
		case float64:
			doubleVal = v
		case int:
			doubleVal = float64(v)
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be a number for type 'double'",
			})
		}
		valueBytes, _ := json.Marshal(doubleVal)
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
		// Validate generic array (mixed types)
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
	case models.TypeIntArray:
		// Validate int array
		arr, ok := req.Value.([]interface{})
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an array for type 'int_array'",
			})
		}
		intArr := make([]int, len(arr))
		for i, v := range arr {
			switch num := v.(type) {
			case float64:
				intArr[i] = int(num)
			case int:
				intArr[i] = num
			default:
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": fmt.Sprintf("All elements must be integers for type 'int_array', found %T at index %d", v, i),
				})
			}
		}
		valueBytes, _ := json.Marshal(intArr)
		valueStr = string(valueBytes)
	case models.TypeDoubleArray:
		// Validate double array
		arr, ok := req.Value.([]interface{})
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an array for type 'double_array'",
			})
		}
		doubleArr := make([]float64, len(arr))
		for i, v := range arr {
			switch num := v.(type) {
			case float64:
				doubleArr[i] = num
			case int:
				doubleArr[i] = float64(num)
			default:
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": fmt.Sprintf("All elements must be numbers for type 'double_array', found %T at index %d", v, i),
				})
			}
		}
		valueBytes, _ := json.Marshal(doubleArr)
		valueStr = string(valueBytes)
	case models.TypeStringArray:
		// Validate string array
		arr, ok := req.Value.([]interface{})
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an array for type 'string_array'",
			})
		}
		strArr := make([]string, len(arr))
		for i, v := range arr {
			str, ok := v.(string)
			if !ok {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": fmt.Sprintf("All elements must be strings for type 'string_array', found %T at index %d", v, i),
				})
			}
			strArr[i] = str
		}
		valueBytes, _ := json.Marshal(strArr)
		valueStr = string(valueBytes)
	case models.TypeBoolArray:
		// Validate bool array
		arr, ok := req.Value.([]interface{})
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Value must be an array for type 'bool_array'",
			})
		}
		boolArr := make([]bool, len(arr))
		for i, v := range arr {
			b, ok := v.(bool)
			if !ok {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": fmt.Sprintf("All elements must be booleans for type 'bool_array', found %T at index %d", v, i),
				})
			}
			boolArr[i] = b
		}
		valueBytes, _ := json.Marshal(boolArr)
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
