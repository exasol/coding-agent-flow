package domain

import "encoding/json"

// OFTValidation is the result of validating a Target Project. It reports whether tracing is valid.
type OFTValidation struct {
	valid bool
}

func NewOFTValidation(valid bool) OFTValidation {
	return OFTValidation{valid: valid}
}

func (validation OFTValidation) Valid() bool {
	return validation.valid
}

// oftValidationResponse is the JSON form of OFTValidation.
type oftValidationResponse struct {
	Valid bool `json:"valid"`
}

// MarshalJSON writes the field valid.
func (validation OFTValidation) MarshalJSON() ([]byte, error) {
	// [impl -> req~oft-tracing-validation~2]
	return json.Marshal(oftValidationResponse{Valid: validation.valid})
}

// UnmarshalJSON reads the field valid.
func (validation *OFTValidation) UnmarshalJSON(data []byte) error {
	var response oftValidationResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}
	*validation = NewOFTValidation(response.Valid)
	return nil
}
