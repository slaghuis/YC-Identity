package models


import (
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

// UserRole type to represent different roles
type UserRole string

const (
	RoleVisitor    UserRole = "visitor"
	RoleCustomer   UserRole = "customer"
	RoleAdmin      UserRole = "admin"
  RoleSysAdmin   UserRole = "sysadmin"
)

type CustomerSegment string

const (
	CustomerSegmentVIP       CustomerSegment = "VIP"
	CustomerSegmentDefault   CustomerSegment = "DEF"
)

type User struct {
    ID              uuid.UUID       `gorm:"type:uuid;primaryKey"`
    Email           string          `gorm:"uniqueIndex;size:320"`
    EmailVerified   bool            `gorm:"default:false"`
    PasswordHash    []byte          `gorm:"type:bytea"` // nil if created via OAuth only
    Name            string          `gorm:"size:200"`
    LastName        string          `gorm:"size:200"`
    PictureURL      string          `gorm:"size:500"`
    Role            UserRole   	    `gorm:"not null;default:customer"`
    Birthday        *time.Time      `gorm:"default:null"`
    Language        string          `gorm:"default:en"`
    RegionCode      string          `gorm:"default:GP"`
    CustomerSegment string          `gorm:"default:DEF"`
    Currency        string          `gorm:"default:ZAR"`    // As per ISO 4217
    Company         string          `gorm:"default:null"`
    Phone           string          `gorm:"default:null"`
    PhoneVerified   bool            `gorm:"default:false"`
    ExclOffers      bool            `gorm:"default:false"`
    OrderUpdates    bool            `gorm:"default:true"`
    Recommend       bool            `gorm:"default:true"`
    Restock         bool            `gorm:"default:false"`
    Events          bool            `gorm:"default:false"`
    Security        bool            `gorm:"default:true"`
    Support         bool            `gorm:"default:false"`
    SMS             bool            `gorm:"default:false"`
    WhatsApp        bool            `gorm:"default:false"`
    EmailNotify     bool            `gorm:"default:true"`
    AppPush         bool            `gorm:"default:false"`

    CreatedAt       time.Time
    UpdatedAt       time.Time

    OAuthAccounts   []OAuthAccount
    Addresses       []Address       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
    if u.ID == uuid.Nil {
        u.ID = uuid.New()
    }
    return nil
}

type OAuthProvider string

const (
    ProviderGoogle   OAuthProvider = "google"
    ProviderFacebook OAuthProvider = "facebook"
)

type OAuthAccount struct {
    ID             uuid.UUID     `gorm:"type:uuid;primaryKey"`
    UserID         uuid.UUID     `gorm:"type:uuid;index"`
    Provider       OAuthProvider `gorm:"index;size:50"`
    ProviderUserID string        `gorm:"index;size:200"`
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

func (oa *OAuthAccount) BeforeCreate(tx *gorm.DB) error {
    if oa.ID == uuid.Nil {
        oa.ID = uuid.New()
    }
    return nil
}

type RefreshToken struct {
    ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
    UserID     uuid.UUID `gorm:"type:uuid;index"`
    TokenHash  []byte    `gorm:"index"` // sha256(refreshToken)
    ExpiresAt  time.Time `gorm:"index"`
    RevokedAt  *time.Time
    CreatedAt  time.Time
    RotatedFrom *uuid.UUID `gorm:"type:uuid"` // previous token id (optional)
}

func (rt *RefreshToken) BeforeCreate(tx *gorm.DB) error {
    if rt.ID == uuid.Nil {
        rt.ID = uuid.New()
    }
    return nil
}
