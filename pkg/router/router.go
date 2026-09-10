package router

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "github.com/slaghuis/YC-Identity/pkg/config"
	"github.com/slaghuis/YC-Identity/pkg/handler"
  "github.com/slaghuis/YC-Identity/pkg/middleware"
  "github.com/slaghuis/YC-Identity/pkg/oauth"
)

func NewRouter(h *handler.Handler, cfg config.Configurations) *gin.Engine {

  oac := oauth.BuildOAuth(cfg)

  r := gin.Default()

  // Health
  r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

  v1 := r.Group("/api/v1")

  // Local auth
  v1.POST("/auth/register",       h.RegisterHandler())
  v1.POST("/auth/login",          h.LoginHandlerLocal(cfg))
  v1.POST("/auth/login-visitor",  h.LoginVisitorHandler(cfg))
  v1.POST("/auth/refresh",        h.RefreshHandler(cfg))
  v1.POST("/auth/logout",         h.LogoutHandler())

  // OAuth (Google/Facebook)
  v1.GET("/auth/oauth/:provider/login",    h.OauthLoginHandler(cfg, oac))     // returns authorization_url (JSON)
  v1.GET("/auth/oauth/:provider/callback", h.OauthCallbackHandler(cfg, oac)) // returns tokens (JSON)

  // Example protected route for your own testing
  auth := v1.Group("/")
  auth.Use(middleware.RequireAccessToken(cfg.Security))
  auth.GET("/whoami", h.WhoamiHandler)

  auth.GET("/info", h.AccountInfoHandler)
  auth.PUT("/info", h.AccountInfoUpdateHandler)
  auth.GET("/notifications", h.AccountInfoNotificationHandler)
  auth.PUT("/notifications/:option", h.AccountNotificationToggle)
  auth.GET("/context", h.AccountGetContext)

  auth.GET("/address", h.ListAddresss)
  auth.GET("/address/:id", h.GetAddress)
  auth.POST("/address", h.CreateAddress)
  auth.PUT("/address/:id", h.UpdateAddress)
  auth.DELETE("/address/:id", h.DeleteAddress)

  return r
}
