package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type Config struct {
	ServerPort int    `validate:"required,range:1024:65535" json:"server_port"`
	DBHost     string `validate:"required,min:3" json:"db_host"`
	MaxRetries int    `validate:"range:1-10" json:"max_retries"`
	EnableSSL  bool   `validate:"required" json:"enalbe_ssl"`
	Timeout    int    `validate:"range:1-300" json:"timeout"`
}

type Validator struct{}

type ValidationError struct {
	Field   string
	Tag     string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("field '%s': %s", e.Field, e.Message)
}

func (v *Validator) Validate(i interface{}) []ValidationError {
	var errors []ValidationError

	val := reflect.ValueOf(i)
	typ := reflect.TypeOf(i)

	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}

	if val.Kind() != reflect.Struct {
		errors = append(errors, ValidationError{
			Field:   "root",
			Message: "input must be a struct",
		})
		return errors
	}

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		validateTag := fieldType.Tag.Get("validate")
		if validateTag == "" {
			continue
		}

		rules := strings.Split(validateTag, ",")
		for _, rule := range rules {
			err := v.validateRule(fieldType.Name, field, rule)
			if err != nil {
				errors = append(errors, *err)
			}
		}
	}

	return errors
}

func (v *Validator) validateRule(fieldName string, field reflect.Value, rule string) *ValidationError {
	parts := strings.Split(rule, ":")
	ruleName := parts[0]

	switch ruleName {
	case "required":
		if isZeroValue(field) {
			return &ValidationError{
				Field:   fieldName,
				Tag:     ruleName,
				Message: "field is required",
			}
		}
	case "min":
		if len(parts) < 2 {
			return nil
		}
		min, _ := strconv.Atoi(parts[1])
		if field.Kind() == reflect.String && len(field.String()) < min {
			return &ValidationError{
				Field:   fieldName,
				Tag:     ruleName,
				Message: fmt.Sprintf("must be at least %d characters", min),
			}
		}
	case "range":
		if len(parts) < 2 {
			return nil
		}
		rangeParts := strings.Split(parts[1], "-")
		if len(rangeParts) != 2 {
			return nil
		}
		min, _ := strconv.Atoi(rangeParts[0])
		max, _ := strconv.Atoi(rangeParts[1])

		if field.Kind() == reflect.Int {
			val := int(field.Int())
			if val < min || val > max {
				return &ValidationError{
					Field:   fieldName,
					Tag:     ruleName,
					Message: fmt.Sprintf("must between %d and %d", min, max),
				}
			}
		}
	}

	return nil
}

func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

func DisplayType(i interface{}) {
	typ := reflect.TypeOf(i)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	fmt.Printf("\n=== Type Information ===\n")
	fmt.Printf("Name: %s\n", typ.Name())
	fmt.Printf("Kind: %s\n", typ.Kind())
	fmt.Printf("Number of fields: %d\n\n", typ.NumField())

	fmt.Println("Fields:")
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fmt.Printf("	%s (type: %s, json: %s, validate: %s)\n", field.Name, field.Type, field.Tag.Get("json"), field.Tag.Get("validate"))
	}
}

func DisplayMethods(i interface{}) {
	typ := reflect.TypeOf(i)

	fmt.Printf("\n=== Methods ===\n")
	fmt.Printf("Number of methods: %d\n", typ.NumMethod())

	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		fmt.Printf("	%s: %v\n", method.Name, method.Type)
	}
}

func SetField(i interface{}, fieldName string, value interface{}) error {
	val := reflect.ValueOf(i)

	if val.Kind() != reflect.Ptr {
		return fmt.Errorf("must pass a pointer to set fields")
	}

	val = val.Elem()
	field := val.FieldByName(fieldName)

	if !field.IsValid() {
		return fmt.Errorf("field %s not found", fieldName)
	}

	if !field.CanSet() {
		return fmt.Errorf("field %s cannot be set", fieldName)
	}

	fieldValue := reflect.ValueOf(value)
	if field.Type() != fieldValue.Type() {
		return fmt.Errorf("type mismatch: expect %s, got %s", field.Type(), fieldValue.Type())
	}

	field.Set(fieldValue)
	return nil
}

func PrettyPrint(i interface{}) {
	prettyPrintRecursive(reflect.ValueOf(i), 0)
}

func prettyPrintRecursive(v reflect.Value, indent int) {
	indentStr := strings.Repeat("  ", indent)

	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			fmt.Printf("%snil\n", indentStr)
			return
		}
		prettyPrintRecursive(v.Elem(), indent)

	case reflect.Struct:
		typ := v.Type()
		fmt.Printf("%s%s {\n", indentStr, typ.Name())
		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)
			fieldType := typ.Field(i)
			fmt.Printf("%s %s: ", indentStr, fieldType.Name)
			prettyPrintRecursive(field, indent+1)
		}
		fmt.Printf("%s}\n", indentStr)
	case reflect.String:
		fmt.Printf("\"%s\"\n", v.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Printf("%d\n", v.Int())
	case reflect.Bool:
		fmt.Printf("%t\n", v.Bool())
	default:
		fmt.Printf("%v\n", v.Interface())
	}
}

func main() {
	fmt.Println("=== config validator with reflection ===\n")

	validConfig := &Config{
		ServerPort: 8080,
		DBHost:     "localhost",
		MaxRetries: 5,
		EnableSSL:  true,
		Timeout:    30,
	}

	fmt.Println("1. validating VALID config:")
	validator := &Validator{}
	errors := validator.Validate(validConfig)
	if len(errors) == 0 {
		fmt.Println("  * validation passed!")
	} else {
		for _, err := range errors {
			fmt.Printf("  x %s\n", err.Error())
		}
	}

	fmt.Println("\n2. Validating INVALID config:")
	invalidConfig := &Config{
		ServerPort: 80,
		DBHost:     "db",
		MaxRetries: 15,
		EnableSSL:  false,
		Timeout:    500,
	}

	errors = validator.Validate(invalidConfig)
	for _, err := range errors {
		fmt.Printf("   ✗ %s\n", err.Error())
	}

	DisplayType(validConfig)
	DisplayMethods(validator)

	fmt.Println("\n=== setting values with reflection===")
	config := &Config{}
	fmt.Println("Before:")
	PrettyPrint(config)

	SetField(config, "ServerPort", 9000)
	SetField(config, "DBHost", "production-db")
	SetField(config, "EnableSSL", true)

	fmt.Println("\nAfter:")
	PrettyPrint(config)

	fmt.Println("\n=== Encoding/Decoding (JSON) ===")
	jsonData, _ := json.MarshalIndent(validConfig, "", "  ")
	fmt.Printf("Encoded:\n%s\n", jsonData)

	var decoded Config
	json.Unmarshal(jsonData, &decoded)
	fmt.Println("\nDecoded:")
	PrettyPrint(&decoded)
}
