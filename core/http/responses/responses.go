// Package responses defines the JSON boundary of the example package endpoint.
package responses

// Greeting is the successful JSON response from the greeting endpoint.
type Greeting struct {
	// Message contains the service's rendered greeting, including its whitespace.
	Message string `json:"message"`
}

// Error is the JSON payload for request validation, service, and enablement
// failures. The controller or middleware selects the HTTP status separately.
type Error struct {
	// Error describes the failure for the response recipient.
	Error string `json:"error"`
	// Fields maps field names to validation rule names and their messages. It is
	// omitted from JSON when nil or empty, as for failures outside validation.
	Fields map[string]map[string]string `json:"fields,omitempty"`
}
