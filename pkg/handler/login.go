package handler

import (
    "crypto/sha256"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "github.com/slaghuis/YC-Identity/pkg/config"
    "github.com/slaghuis/YC-Identity/pkg/models"
)

type registerRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
    Name     string `json:"name"`
}

type loginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type tokenPairResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    UserID       string `json:"user_id"`
    ExpiresIn    int64  `json:"expires_in"` // seconds for access token
}

func (h *Handler)RegisterHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        var in registerRequest
        if err := c.ShouldBindJSON(&in); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        pw, err := h.hashPassword(in.Password)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "hash error"})
            return
        }
        user := &models.User{
            Email:        in.Email,
            EmailVerified: false,
            PasswordHash: pw,
            Name:         in.Name,
            Role:         models.RoleCustomer,
        }
        if err := h.db.Create(user).Error; err != nil {
            c.JSON(http.StatusConflict, gin.H{"error": "email exists"})
            return
        }
        c.JSON(http.StatusCreated, gin.H{"user_id": user.ID.String()})
    }
}

func (h *Handler)LoginHandlerLocal(cfg config.Configurations) gin.HandlerFunc {
    return func(c *gin.Context) {
        var in loginRequest
        if err := c.ShouldBindJSON(&in); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        var u models.User
        if err := h.db.Where("email = ?", in.Email).Take(&u).Error; err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }
        if u.PasswordHash == nil || h.checkPassword(u.PasswordHash, in.Password) != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }
        access, _, err := h.mintAccessToken(cfg, &u)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue access token"})
            return
        }
        plain, hash, err := h.newOpaqueRefreshToken()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue refresh token"})
            return
        }
        rt := &models.RefreshToken{
            UserID:    u.ID,
            TokenHash: hash,
            ExpiresAt: time.Now().Add(cfg.Security.RefreshTokenTTL),
        }
        if err := h.db.Create(rt).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "persist refresh token"})
            return
        }
        c.JSON(http.StatusOK, tokenPairResponse{
            AccessToken:  access,
            RefreshToken: plain,
            UserID:       u.ID.String(),
            ExpiresIn:    int64(cfg.Security.AccessTokenTTL.Seconds()),
        })
    }
}

func (h *Handler)LoginVisitorHandler(cfg config.Configurations) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Generate a new anonymous user identity
        u := models.User{
            ID:    uuid.New(),
            Email: "",          // no email for visitor
            Name:  "Visitor",   // optional placeholder
            Role:  models.RoleVisitor, // important: mark as visitor
        }

        // Mint access token with visitor role
        access, _, err := h.mintAccessToken(cfg, &u)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue access token"})
            return
        }

        // Mint refresh token
        plain, hash, err := h.newOpaqueRefreshToken()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue refresh token"})
            return
        }

        rt := &models.RefreshToken{
            UserID:    u.ID,
            TokenHash: hash,
            ExpiresAt: time.Now().Add(cfg.Security.RefreshTokenTTL),
        }
        if err := h.db.Create(rt).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "persist refresh token"})
            return
        }

        // Respond with token pair
        c.JSON(http.StatusOK, tokenPairResponse{
            AccessToken:  access,
            RefreshToken: plain,
            UserID:       u.ID.String(),
            ExpiresIn:    int64(cfg.Security.AccessTokenTTL.Seconds()),
        })
    }
}

type refreshRequest struct {
    RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *Handler)RefreshHandler(cfg config.Configurations) gin.HandlerFunc {
    return func(c *gin.Context) {
        var in refreshRequest
        if err := c.ShouldBindJSON(&in); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        // find by token hash
        s := sha256Sum(in.RefreshToken)
        var rt models.RefreshToken
        if err := h.db.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > NOW()", s).
            Take(&rt).Error; err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
            return
        }
        // rotate
        rt.RevokedAt = ptrTime(time.Now())
        _ = h.db.Save(&rt).Error

        var u models.User
        if err := h.db.Take(&u, "id = ?", rt.UserID).Error; err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
            return
        }
        access, _, err := h.mintAccessToken(cfg, &u)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue access token"})
            return
        }
        newPlain, newHash, err := h.newOpaqueRefreshToken()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "issue refresh token"})
            return
        }
        newRT := &models.RefreshToken{
            UserID:      u.ID,
            TokenHash:   newHash,
            ExpiresAt:   time.Now().Add(cfg.Security.RefreshTokenTTL),
            RotatedFrom: &rt.ID,
        }
        if err := h.db.Create(newRT).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "persist refresh token"})
            return
        }
        c.JSON(http.StatusOK, tokenPairResponse{
            AccessToken:  access,
            RefreshToken: newPlain,
            UserID:       u.ID.String(),
            ExpiresIn:    int64(cfg.Security.AccessTokenTTL.Seconds()),
        })
    }
}

func (h *Handler)LogoutHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        var in refreshRequest
        if err := c.ShouldBindJSON(&in); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        k := sha256Sum(in.RefreshToken)
        _ = h.db.Model(&models.RefreshToken{}).
            Where("token_hash = ?", k).
            Update("revoked_at", time.Now()).Error
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    }
}

func sha256Sum(s string) []byte {
    h := sha256.Sum256([]byte(s))
    return h[:]
}

func ptrTime(t time.Time) *time.Time { return &t }
