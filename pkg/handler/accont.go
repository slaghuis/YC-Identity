package handler

import (
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
//    "github.com/google/uuid"
    "gorm.io/gorm"

    "github.com/slaghuis/YC-Identity/pkg/models"
)

func (h *Handler) WhoamiHandler(c *gin.Context) {
    var u models.User
    role := c.GetString("user_role")
    if role == "visitor" {
      //u.ID = uid
      u.Email = ""
      u.Name = "Visitor"
      u.Role = "visitor"
      u.PictureURL = ""
    } else {
      uid := c.GetString("user_id")
      if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
          c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
          return
      }
    }

    c.JSON(http.StatusOK, gin.H{
        // "user_id": u.ID,         // Is it a vulnerability to share this?  Why do I need to share it?
        "email":      u.Email,
        "name":       u.Name,
        "last_name":  u.LastName,
        "role":       u.Role,
        "picture":    u.PictureURL,
    })
}

func (h *Handler) AccountInfoHandler(c *gin.Context) {
    uid := c.GetString("user_id")
    var u models.User
    if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
      "name":            u.Name,
      "last_name":       u.LastName,
      "picture_url":     u.PictureURL,
      "role":            u.Role,
      "birthdate":       u.Birthday,
      "language":        u.Language,
      "company":         u.Company,
      "email":           u.Email,
      "email_verified":  u.EmailVerified,
      "phone":           u.Phone,
      "phone_verified" : u.PhoneVerified,
    })
}

type UpdateAccountInfoRequest struct {
    Name          string          `json:"name"`
    LastName      string          `json:"last_name"`
    //PictureURL    string          `json:"picture_url"`
    //Role          UserRole   	    `json:"role"`
    Birthday      *time.Time      `json:"birthdate"`
    Language      string          `json:"language"`
    //Company       string          `json:"company"`
    Phone         string          `json:"phone"`
    //PhoneVerified bool            `json:"phone_verified"`
    Email         string          `json:"email"`
    //EmailVerified bool            `json:"email_verified"`
}

func (h *Handler) AccountInfoUpdateHandler(c *gin.Context) {
  var in UpdateAccountInfoRequest
  if err := c.ShouldBindJSON(&in); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
  }

  uid := c.GetString("user_id")

  if err := h.db.Model(&models.User{}).Where("id = ?", uid).Updates(map[string]interface{}{
    "name":         in.Name,
    "last_name":    in.LastName,
    "phone":        in.Phone,
    "email":        in.Email,
  }).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
      return
  }

  var u models.User
  if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
      return
  }

  c.JSON(http.StatusOK, gin.H{
    "email":           u.Email,
    "email_verified":  u.EmailVerified,
    "name":            u.Name,
    "last_name":       u.LastName,
    "picture_url":     u.PictureURL,
    "role":            u.Role,
    "birthdate":       u.Birthday,
    "language":        u.Language,
    "company":         u.Company,
    "phone":           u.Phone,
    "phone_verified" : u.PhoneVerified,
  })

}

func (h *Handler) AccountInfoNotificationHandler(c *gin.Context) {
    var u models.User
    uid := c.GetString("user_id")
    if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
      "exclusive_offers": u.ExclOffers,
      "order_updates":    u.OrderUpdates,
      "recommend":        u.Recommend,
      "restock":          u.Restock,
      "events":           u.Events,
      "security":         u.Security,
      "support":          u.Support,
      "sms":              u.SMS,
      "whatsapp":         u.WhatsApp,
      "email_notify":     u.EmailNotify,
      "app_push":         u.AppPush,
    })
}

func (h *Handler)AccountNotificationToggle(c *gin.Context) {
  option := c.Param("option")
  uid := c.GetString("user_id")

  // Toggle this bad boy in PostrgeSQL
  expr := fmt.Sprintf("Not(\"%s\")",option)
  if err := h.db.Debug().Model(&models.User{}).Where("id = ?", uid).Update(option, gorm.Expr(expr)); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
    return
  }

  // Read the notifications and return
  var u models.User
  if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
      return
  }

  c.JSON(http.StatusOK, gin.H{
    "exclusive_offers": u.ExclOffers,
    "order_updates":    u.OrderUpdates,
    "recommend":        u.Recommend,
    "restock":          u.Restock,
    "events":           u.Events,
    "security":         u.Security,
    "support":          u.Support,
    "sms":              u.SMS,
    "whatsapp":         u.WhatsApp,
    "email_notify":     u.EmailNotify,
    "app_push":         u.AppPush,
  })
}


func (h *Handler)AccountGetContext(c *gin.Context) {
  uid := c.GetString("user_id")
  role := c.GetString("user_role")

  var u models.User
  if role == "visitor" {
    u.RegionCode = "GP"
    u.CustomerSegment = "VISITOR"
    u.Currency = "ZAR"
  } else {
    if err := h.db.Take(&u, "id = ?", uid).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
        return
    }
  }
  c.JSON(http.StatusOK, gin.H{
    "region_code"       : u.RegionCode,
    "customer_segment"  : u.CustomerSegment,
    "currency_code"     : u.Currency,
  })

}
