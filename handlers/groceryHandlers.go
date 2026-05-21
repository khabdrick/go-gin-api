package handlers

import (
  "net/http"
  "strconv"

  "go-gin-api/data"
  "go-gin-api/models"

  "github.com/gin-gonic/gin"
)

// AddGroceryItem creates a new grocery item.
//
// @Summary Create grocery item
// @Description Add a new grocery item to inventory
// @Tags groceries
// @Accept json
// @Produce json
// @Param item body models.GroceryItem true "Grocery item payload"
// @Success 201 {object} models.GroceryItem
// @Failure 400 {object} map[string]string
// @Router /groceries [post]
func AddGroceryItem(c *gin.Context) {
  var newItem models.GroceryItem

  if err := c.ShouldBindJSON(&newItem); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
  }

  newItem.ID = data.IDCounter
  data.GroceryDB = append(data.GroceryDB, newItem)
  data.IDCounter++

  c.JSON(http.StatusCreated, newItem)
}

// GetGroceryItem retrieves a grocery item by ID.
//
// @Summary Get grocery item
// @Description Fetch a grocery item using its ID
// @Tags groceries
// @Produce json
// @Param id path int true "Grocery Item ID"
// @Success 200 {object} models.GroceryItem
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /groceries/{id} [get]
func GetGroceryItem(c *gin.Context) {
  id, err := strconv.Atoi(c.Param("id"))
  if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
    return
  }

  for _, item := range data.GroceryDB {
    if item.ID == id {
      c.JSON(http.StatusOK, item)
      return
    }
  }

  c.JSON(http.StatusNotFound, gin.H{"message": "Item not found"})
}

// ListGroceryItems retrieves all grocery items.
//
// @Summary List grocery items
// @Description Get all grocery items in inventory
// @Tags groceries
// @Produce json
// @Success 200 {array} models.GroceryItem
// @Router /groceries [get]
func ListGroceryItems(c *gin.Context) {
  c.JSON(http.StatusOK, data.GroceryDB)
}

// UpdateGroceryItem updates a grocery item by ID.
//
// @Summary Update grocery item
// @Description Update an existing grocery item
// @Tags groceries
// @Accept json
// @Produce json
// @Param id path int true "Grocery Item ID"
// @Param item body models.GroceryItem true "Updated grocery item"
// @Success 200 {object} models.GroceryItem
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /groceries/{id} [put]
func UpdateGroceryItem(c *gin.Context) {
  id, err := strconv.Atoi(c.Param("id"))
  if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
    return
  }

  var updatedItem models.GroceryItem
  if err := c.ShouldBindJSON(&updatedItem); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
  }

  for index, item := range data.GroceryDB {
    if item.ID == id {
      data.GroceryDB[index].Name = updatedItem.Name
      data.GroceryDB[index].Count = updatedItem.Count
      data.GroceryDB[index].Category = updatedItem.Category
      c.JSON(http.StatusOK, data.GroceryDB[index])
      return
    }
  }

  c.JSON(http.StatusNotFound, gin.H{"message": "Item not found"})
}

// DeleteGroceryItem deletes a grocery item by ID.
//
// @Summary Delete grocery item
// @Description Remove a grocery item from inventory
// @Tags groceries
// @Produce json
// @Param id path int true "Grocery Item ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /groceries/{id} [delete]
func DeleteGroceryItem(c *gin.Context) {
  id, err := strconv.Atoi(c.Param("id"))
  if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
    return
  }

  for index, item := range data.GroceryDB {
    if item.ID == id {
      data.GroceryDB = append(data.GroceryDB[:index], data.GroceryDB[index+1:]...)
      c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully"})
      return
    }
  }

  c.JSON(http.StatusNotFound, gin.H{"message": "Item not found"})
}
