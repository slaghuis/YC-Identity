package handler

import (
    "crypto/rand"
    "encoding/base64"
    "errors"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/oauth2"
    "gorm.io/gorm"
    "github.com/slaghuis/YC-Identity/pkg/config"
    "github.com/slaghuis/YC-Identity/pkg/models"
    "github.com/slaghuis/YC-Identity/pkg/oauth"
)

func randState() (string, error) {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return base64.RawURLEncoding.EncodeToString(b), nil
}

func (h *Handler)OauthLoginHandler(cfg config.Configurations, oac *oauth.OAuthClients) gin.HandlerFunc {
    return func(c *gin.Context) {
        provider := c.Param("provider")
        oc, err := oauth.OauthConfigForProvider(oac, provider)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        state, err := randState()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "state error"})
            return
        }
        // store state in a short-lived cookie
        //ERROR TODO ERIC - Cant work with cookies!
        // c.SetCookie("oauth_state_"+provider, state, 300, "/", cfg.CookieDomain, cfg.CookieSecure, true)
        authURL := oc.AuthCodeURL(state, oauth2.AccessTypeOffline)
        c.JSON(http.StatusOK, gin.H{"authorization_url": authURL})
    }
}

func (h *Handler)OauthCallbackHandler(cfg config.Configurations, oac *oauth.OAuthClients) gin.HandlerFunc {
    return func(c *gin.Context) {
        provider := c.Param("provider")
        oc, err := oauth.OauthConfigForProvider(oac, provider)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        // validate state
        state := c.Query("state")
        /*ERROR TODO ERIC  -- Cant use cookies here ! */
        cookie, err := c.Cookie("oauth_state_" + provider)
        if err != nil || cookie == "" || state != cookie {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
            return
        }
        code := c.Query("code")
        if code == "" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
            return
        }
        ctx := c.Request.Context()
        tok, err := oc.Exchange(ctx, code)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "code exchange failed"})
            return
        }

        var info *oauth.OAuthUserInfo
        switch provider {
        case "google":
            info, err = oauth.FetchGoogleUserInfo(ctx, tok)
        case "facebook":
            info, err = oauth.FetchFacebookUserInfo(ctx, tok)
        default:
            err = errors.New("unsupported")
        }
        if err != nil {
            c.JSON(http.StatusBadGateway, gin.H{"error": "fetch userinfo failed"})
            return
        }

        // Upsert user + oauth account
        var user models.User
        err = h.db.Transaction(func(tx *gorm.DB) error {
            // Attempt to locate existing by OAuth linkage first
            var oa models.OAuthAccount
            if err := tx.Where("provider = ? AND provider_user_id = ?", provider, info.ProviderUserID).Take(&oa).Error; err == nil {
                return tx.Take(&user, "id = ?", oa.UserID).Error
            }

            // Else try by email (if present)
            if info.Email != "" {
                if err := tx.Where("email = ?", info.Email).Take(&user).Error; err == nil {
                    // link new oauth account to existing user
                    oa = models.OAuthAccount{
                        UserID:         user.ID,
                        Provider:       models.OAuthProvider(provider),
                        ProviderUserID: info.ProviderUserID,
                    }
                    return tx.Create(&oa).Error
                }
            }

            // Create new user
            user = models.User{
                Email:         info.Email, // may be empty (Facebook can omit)
                EmailVerified: info.EmailVerified,
                Name:          info.Name,
                PictureURL:    info.Picture,
            }
            if err := tx.Create(&user).Error; err != nil {
                return err
            }
            oa = models.OAuthAccount{
                UserID:         user.ID,
                Provider:       models.OAuthProvider(provider),
                ProviderUserID: info.ProviderUserID,
            }
            return tx.Create(&oa).Error
        })
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "persist user failed"})
            return
        }

        // mint tokens
        access, _, err := h.mintAccessToken(cfg, &user)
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
            UserID:    user.ID,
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
            UserID:       user.ID.String(),
            ExpiresIn:    int64(cfg.Security.AccessTokenTTL.Seconds()),
        })
    }
}
