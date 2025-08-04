package main

import (
	"fmt"
	"log"
	"os"

	"github.com/oarkflow/jsonschema"
)

func main() {
	schemaContent, err := os.ReadFile("schema.json")
	if err != nil {
		log.Fatal(err)
	}
	// Compile schema
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(schemaContent)
	if err != nil {
		log.Fatal(err)
	}
	// Valid data
	validData := map[string]interface{}{
		"first_name": "John",
		"age":        30,
	}
	if schema.Validate(validData).IsValid() {
		fmt.Println("✅ Valid data passed")
	} else {
		fmt.Println("❌ Valid data failed")
		fmt.Println(schema.Validate(validData).Errors)
		return
	}
}
