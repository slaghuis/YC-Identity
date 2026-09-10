package handler

import (
    "golang.org/x/crypto/bcrypt"
)

func (h *Handler)hashPassword(pw string) ([]byte, error) {
    return bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
}

func (h *Handler)checkPassword(hash []byte, pw string) error {
    return bcrypt.CompareHashAndPassword(hash, []byte(pw))
}
