package dto

// JSON represents the standard API response format.
type JSON struct {
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"` // omitempty will omit the field if it's nil or zero value
}
