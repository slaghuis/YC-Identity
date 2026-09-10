package handler
/* ************************************************************************************
 * Usage Flow
 * ************************************************************************************ */

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "github.com/google/uuid"
	"github.com/slaghuis/YC-Identity/pkg/models"
)

type AddAddressRequestBody struct {
    Primary       bool      `json:"primary"`
    Name          string    `json:"name"`
    Country       string    `json:"country"`
    Street        string    `json:"street"`
    Apartment     string    `json:"apartment"`
    City          string    `json:"city"`
    Province      string    `json:"province"`
    PostalCode    string    `json:"postal_code"`
}

func (h *Handler) CreateAddress(c *gin.Context) {
    uid := c.GetString("user_id")

    // Parse the string into a uuid.UUID type
	  id, err := uuid.Parse(uid)
	  if err != nil {
      c.AbortWithError(http.StatusUnauthorized, err)
      return
	  }

    body := AddAddressRequestBody{}
    if err := c.BindJSON(&body); err != nil {
          c.AbortWithError(http.StatusBadRequest, err)
          return
    }

    var item models.Address
    item.UserID        = id
    item.Primary       = body.Primary
    item.Name          = body.Name
    item.Country       = body.Country
    item.Street        = body.Street
    item.Apartment     = body.Apartment
    item.City          = body.City
    item.Province      = body.Province
    item.PostalCode    = body.PostalCode

    if result := h.db.Create(&item); result.Error != nil {
        c.AbortWithError(http.StatusBadRequest, result.Error)
        return
    }

    c.JSON(http.StatusCreated, gin.H{
      "id"           : item.ID,
      "primary"      : item.Primary,
      "name"         : item.Name,
      "street"       : item.Street,
      "country"      : item.Country,
      "apartment"    : item.Apartment,
      "city"         : item.City,
      "province"     : item.Province,
      "postal_code"  : item.PostalCode,
    })
}

type UpdateAddressRequestBody struct {
    Primary       bool      `json:"primary"`
    Name          string    `json:"name"`
    Country       string    `json:"country"`
    Apartment     string    `json:"apartment"`
    Street        string    `json:"street"`
    City          string    `json:"city"`
    Province      string    `json:"province"`
    PostalCode    string    `json:"postal_code"`
}


func (h *Handler) UpdateAddress(c *gin.Context) {
    id := c.Param("id")
    body := UpdateAddressRequestBody{}

    if err := c.BindJSON(&body); err != nil {
        c.AbortWithError(http.StatusBadRequest, err)
        return
    }

    var item models.Address

    if result := h.db.First(&item, id); result.Error != nil {
        c.AbortWithError(http.StatusNotFound, result.Error)
        return
    }

    item.Primary       = body.Primary
    item.Name          = body.Name
    item.Country       = body.Country
    item.Apartment     = body.Apartment
    item.Street        = body.Street
    item.City          = body.City
    item.Province      = body.Province
    item.PostalCode    = body.PostalCode

    h.db.Save(&item)

    c.JSON(http.StatusOK, gin.H{
      "id"           : item.ID,
      "primary"      : item.Primary,
      "name"         : item.Name,
      "country"      : item.Country,
      "street"       : item.Street,
      "apartment"    : item.Apartment,
      "city"         : item.City,
      "province"     : item.Province,
      "postal_code"  : item.PostalCode,
    })
}

type GetAddressItem struct{
  ID            uint      `json:"id"`
  Primary       bool      `json:"primary"`
  Name          string    `json:"name"`
  Country       string    `json:"country"`
  Street        string    `json:"street"`
  Apartment     string    `json:"apartment"`
  City          string    `json:"city"`
  Province      string    `json:"province"`
  PostalCode    string    `json:"postal_code"`
}


func (h *Handler) GetAddress(c *gin.Context) {
    id := c.Param("id")
    var item models.Address
    if err := h.db.
        First(&item, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
        return
    }

    response := GetAddressItem{
      ID           : item.ID            ,
      Primary      : item.Primary   ,
      Name         : item.Name      ,
      Country      : item.Country   ,
      Street       : item.Street,
      Apartment    : item.Apartment ,
      City         : item.City      ,
      Province     : item.Province  ,
      PostalCode   : item.PostalCode,
    }

    c.JSON(http.StatusOK, response)
}

type AddressListItem struct {
  ID            uint      `json:"id"`
  Primary       bool      `json:"primary"`
  Name          string    `json:"name"`
  Country       string    `json:"country"`
  Street        string    `json:"street"`
  Apartment     string    `json:"apartment"`
  City          string    `json:"city"`
  Province      string    `json:"province"`
  PostalCode    string    `json:"postal_code"`
}

func (h *Handler) ListAddresss(c *gin.Context) {
  uid := c.GetString("user_id")

  var addressList []AddressListItem
  err := h.db.Table("dbo.addresses").
  Select(`addresses.id as id,
    addresses.primary as primary,
    addresses.name as name,
    addresses.country as country,
    addresses.street as street,
    addresses.apartment as apartment,
    addresses.city as city,
    addresses.province as province,
    addresses.postal_code as postal_code`).
  Joins("JOIN dbo.users ON addresses.user_id=users.id").
  Where("users.id = ?", uid).
  Order("addresses.primary desc, addresses.name asc").
  Scan(&addressList).Error

  if err != nil {
    c.JSON(http.StatusNotFound, gin.H{"error": "adresses not found"})
    return
  }

  c.JSON(http.StatusOK, addressList)
}

func (h *Handler) DeleteAddress(c *gin.Context) {
  id := c.Param("id")

  if result := h.db.Delete(&models.Address{}, id); result.Error != nil {
      c.AbortWithError(http.StatusInternalServerError, result.Error)
      return
  }

  c.JSON(http.StatusOK, gin.H{
      "status": "success",
      "message": "Address successfully deleted",
  })
}
