package models


import (
    "time"

    "github.com/google/uuid"
)

type Address struct {
    ID            uint        `gorm:"type:uuid;primaryKey"`
    UserID        uuid.UUID   `gorm:"type:uuid;not null"` // Foreign key referencing User.ID
    Primary       bool
    Name          string
    Country       string
    Street        string
    Apartment     string
    City          string
    Province      string
    PostalCode    string

    CreatedAt     time.Time
    UpdatedAt     time.Time
}
