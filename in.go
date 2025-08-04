package jsonschema

import "fmt"

// evaluateIn checks if the data's value matches one of the string values specified in the "in" field.
//
// According to the custom "in" extension:
//   - The value of the "in" keyword must be an array of strings.
//   - An instance validates successfully against this keyword if its value is equal to one of the elements in this keyword's array value.
//   - Elements in the array should be unique; implementations must not rely on the presence of duplicate values.
//
// This method ensures that the data instance conforms to the string values defined in the "in" field.
// If the instance does not match any of the string values, it returns an EvaluationError detailing the allowed values.
//
// The "in" field is a convenience extension for string-only enumerations.
func evaluateIn(schema *Schema, instance interface{}) *EvaluationError {
	if len(schema.In) == 0 {
		return nil // No in values, so no validation needed
	}

	// Convert instance to string for comparison
	instanceStr, ok := instance.(string)
	if !ok {
		return NewEvaluationError("in", "value_not_string", "Value {received} should be a string to match 'in' values: {expected}", map[string]interface{}{
			"received": fmt.Sprintf("%v", instance),
			"expected": schema.In,
		})
	}

	// Check if the instance matches any of the "in" values
	for _, inValue := range schema.In {
		if instanceStr == inValue {
			return nil // Found a match
		}
	}

	return NewEvaluationError("in", "value_not_in_list", "Value {received} should be one of the allowed values: {expected}", map[string]interface{}{
		"received": instanceStr,
		"expected": schema.In,
	})
}
