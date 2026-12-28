package requests

import "fmt"

type ListRequest struct {
	Login string `json:"login"`
	Key   string `json:"key"`
	Value string `json:"value"`
	Limit int    `json:"limit"`
}

func (r *ListRequest) Validate() error {
	if r.Key != "" && r.Value == "" {
		return fmt.Errorf("ivalid key/value pair")
	}

	if r.Key == "" && r.Value != "" {
		return fmt.Errorf("ivalid key/value pair")
	}

	if r.Limit <= 0 {
		return fmt.Errorf("limit must be positive")
	}

	return nil
}
