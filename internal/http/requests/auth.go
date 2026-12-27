package requests

import (
	"fmt"

	"github.com/leonid6372/docs-service/pkg/regexp"
)

type RegisterRequest struct {
	Token    string `json:"token"`
	Login    string `json:"login"`
	Password string `json:"pswd"`
}

func (r *RegisterRequest) Validate() error {
	if r.Token == "" {
		return fmt.Errorf("empty token")
	}

	if !regexp.ValidLogin(r.Login) {
		return fmt.Errorf("invalid login")
	}

	if !regexp.ValidPassword(r.Password) {
		return fmt.Errorf("invalid password")
	}

	return nil
}
