// Package responses defines the JSON boundary of the example package endpoint.
package responses

type Greeting struct {
	Message string `json:"message"`
}

type Error struct {
	Error  string                       `json:"error"`
	Fields map[string]map[string]string `json:"fields,omitempty"`
}
