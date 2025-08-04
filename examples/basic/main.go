package main

import (
	"fmt"
	"log"

	"github.com/oarkflow/jsonschema"
)

func main() {
	// Compile schema
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile([]byte(`{
    "type": "object",
    "properties": {
        "name": {
            "type": "object",
            "properties": {
                "firstName": {
                    "type": "string",
                    "enum": [ "John", "Jane" ]
                },
                "middleName": {
                    "type": "string"
                },
                "lastName": {
                    "type": "string"
                }
            },
            "required": [ "firstName" ]
        },
        "auth": {
            "type": "object",
            "properties": {
                "token": {
                    "type": "string"
                }
            },
            "required": [ "token" ]
        },
        "age": { "type": "number" }
    },
    "required": [ "name", "age" ]
}
`))
	if err != nil {
		log.Fatal(err)
	}
	// Valid data
	validData := map[string]interface{}{
		"name": map[string]interface{}{
			"firstName": "John",
		},
		"age": 30,
	}
	if schema.Validate(validData).IsValid() {
		fmt.Println("✅ Valid data passed")
	} else {
		fmt.Println("❌ Valid data failed")
		fmt.Println(schema.Validate(validData).Errors)
		return
	}
}
