package logger

import "go.uber.org/zap"

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// Int creates an integer field
func Int(key string, value int) zap.Field {
	return zap.Int(key, value)
}

// String creates a string field
func String(key string, value string) zap.Field {
	return zap.String(key, value)
}

// Error creates an error field
func Error(err error) zap.Field {
	return zap.Error(err)
}

// Float64 creates a float64 field
func Float64(key string, value float64) zap.Field {
	return zap.Float64(key, value)
}

// Any creates a field with any value
func Any(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}
