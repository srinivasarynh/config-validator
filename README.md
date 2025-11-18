# Config Validator with Reflection

A simple production-grade configuration validator built with Go reflection to learn Chapter 12 concepts.

## What It Does

Validates struct fields using custom tags, demonstrates all reflection concepts:
- ✅ Type and value inspection
- ✅ Struct field tags
- ✅ Setting values dynamically
- ✅ Recursive value printing
- ✅ Method introspection
- ✅ Encoding/decoding

## Quick Start

```bash
# Run the project
go run main.go
```

## Usage Example

```go
type Config struct {
    ServerPort int    `validate:"required,range:1024-65535"`
    DBHost     string `validate:"required,min:3"`
    MaxRetries int    `validate:"range:1-10"`
}

validator := &Validator{}
errors := validator.Validate(&config)

if len(errors) > 0 {
    // Handle validation errors
}
```

## Validation Rules

| Rule | Example | Description |
|------|---------|-------------|
| `required` | `validate:"required"` | Field cannot be zero value |
| `min:N` | `validate:"min:3"` | String minimum length |
| `range:X-Y` | `validate:"range:1-100"` | Number must be in range |

## Key Functions

- **`Validate(i interface{})`** - Validates any struct using reflection
- **`DisplayType(i interface{})`** - Shows type information and field tags
- **`SetField(i interface{}, name, value)`** - Sets struct fields dynamically
- **`PrettyPrint(i interface{})`** - Recursively prints nested values
- **`DisplayMethods(i interface{})`** - Lists all methods of a type

## What You'll Learn

**Chapter 12 Reflection Concepts:**
1. Why use reflection? (runtime type inspection)
2. `reflect.Type` and `reflect.Value` basics
3. Recursive value printing
4. Encoding/decoding data structures
5. Setting variables with reflection
6. Accessing struct field tags
7. Displaying type methods
8. When NOT to use reflection

## Real-World Use Cases

This pattern is used in:
- **Web frameworks** (Gin, Echo) - request validation
- **ORMs** (GORM) - database mapping
- **Testing** (testify) - mock generation
- **Config libraries** (viper) - parsing config files

## Performance Note

⚠️ Reflection is slower than direct field access. Use it for:
- Configuration validation (happens once at startup)
- Serialization/deserialization
- Building generic libraries

Don't use it in hot paths or performance-critical code.

## Output Example

```
=== Config Validator with Reflection ===

1. Validating VALID config:
   ✓ Validation passed!

2. Validating INVALID config:
   ✗ field 'ServerPort': must be between 1024 and 65535
   ✗ field 'DBHost': must be at least 3 characters
   ✗ field 'MaxRetries': must be between 1 and 10
   ✗ field 'Timeout': must be between 1 and 300

=== Type Information ===
Name: Config
Kind: struct
Number of fields: 5

Fields:
  ServerPort (type: int, json: server_port, validate: required,range:1024-65535)
  DBHost (type: string, json: db_host, validate: required,min:3)
  ...
```

## License

MIT
