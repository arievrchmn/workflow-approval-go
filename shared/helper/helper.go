package helper

import (
	"os"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var validate = validator.New()

func GetUUIDV7() string {
	return uuid.Must(uuid.NewV7()).String()
}

func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GetIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func GetDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func ValidateStruct(s interface{}) string {
	err := validate.Struct(s)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			switch err.Tag() {
			case "required":
				return err.Field() + " is required"
			case "number":
				return err.Field() + " must be a number"
			case "min":
				return err.Field() + " must be at least " + err.Param()
			case "max":
				return err.Field() + " must be at most " + err.Param()
			default:
				return err.Field() + " is invalid"
			}
		}
	}
	return ""
}
