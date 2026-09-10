package handler

import (
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "time"

    "github.com/golang-jwt/jwt/v5"

    "github.com/slaghuis/YC-Identity/pkg/config"
    "github.com/slaghuis/YC-Identity/pkg/models"
)

type AccessClaims struct {
    Sub     string `json:"sub"` // user id
    Role    models.UserRole `json:"role,omitempty"`
    Email   string `json:"email,omitempty"`
    Name    string `json:"name,omitempty"`
    jwt.RegisteredClaims
}

func (h *Handler)mintAccessToken(cfg config.Configurations, user *models.User) (string, time.Time, error) {
    now := time.Now()
    exp := now.Add(cfg.Security.AccessTokenTTL)
    claims := AccessClaims{
        Sub:   user.ID.String(),
        Email: user.Email,
        Role:  user.Role,
        Name:  user.Name,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    cfg.Security.JWTIssuer,
            Subject:   user.ID.String(),
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(exp),
        },
    }
    t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := t.SignedString([]byte(cfg.Security.JWTSigningKey))
    return signed, exp, err
}

func (h *Handler)parseAccessToken(cfg config.Configurations, token string) (*AccessClaims, error) {
    t, err := jwt.ParseWithClaims(token, &AccessClaims{}, func(tok *jwt.Token) (interface{}, error) {
        return []byte(cfg.Security.JWTSigningKey), nil
    })
    if err != nil || !t.Valid {
        return nil, err
    }
    claims, _ := t.Claims.(*AccessClaims)
    return claims, nil
}

func (h *Handler)newOpaqueRefreshToken() (plain string, hash []byte, err error) {
    buf := make([]byte, 32)
    if _, err = rand.Read(buf); err != nil {
        return "", nil, err
    }
    plain = base64.RawURLEncoding.EncodeToString(buf)
    k := sha256.Sum256([]byte(plain))
    return plain, k[:], nil
}
