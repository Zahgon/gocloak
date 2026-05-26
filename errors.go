package gocloak

// HTTPErrorResponse is a model of an error response
type HTTPErrorResponse struct {
	Error       string `json:"error,omitempty"`
	Message     string `json:"errorMessage,omitempty"`
	Description string `json:"error_description,omitempty"`
}

// String returns a string representation of an error
func (e HTTPErrorResponse) String() string { _ = "STUB: not implemented"; return "" }

// NotEmpty validates that error is not emptyp
func (e HTTPErrorResponse) NotEmpty() bool { _ = "STUB: not implemented"; return false }
