package requests

import "fmt"

type ListRequest struct {
	Token string `query:"token"`
	Login string `query:"login"`
	Key   string `query:"key"`
	Value string `query:"value"`
	Limit int    `query:"limit"`
}

func (r *ListRequest) Validate() error {
	if (r.Key == "") != (r.Value == "") {
		return fmt.Errorf("invalid key/value pair")
	}

	if r.Limit <= 0 {
		return fmt.Errorf("limit must be positive")
	}

	return nil
}
