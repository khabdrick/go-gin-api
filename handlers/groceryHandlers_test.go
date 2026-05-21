package handlers

import (
  "bytes"
  "net/http"
  "net/http/httptest"
  "testing"

  "go-gin-api/data"
  "go-gin-api/models"

  "github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
  gin.SetMode(gin.TestMode)

  r := gin.Default()
  r.POST("/groceries", AddGroceryItem)
  r.GET("/groceries", ListGroceryItems)
  r.GET("/groceries/:id", GetGroceryItem)
  r.PUT("/groceries/:id", UpdateGroceryItem)
  r.DELETE("/groceries/:id", DeleteGroceryItem)

  return r
}

func resetDatabase() {
  data.GroceryDB = []models.GroceryItem{}
  data.IDCounter = 1
}

func TestAddGroceryItem(t *testing.T) {
  resetDatabase()
  router := setupRouter()

  payload := []byte(`{
    "name":"Rice",
    "count":2,
    "category":"Grains"
  }`)

  req, _ := http.NewRequest("POST", "/groceries", bytes.NewBuffer(payload))
  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusCreated {
    t.Errorf("Expected status 201, got %d", recorder.Code)
  }
}

func TestAddInvalidGroceryItem(t *testing.T) {
  resetDatabase()
  router := setupRouter()

  payload := []byte(`{
    "name":"Rice",
    "count":"two"
  }`)

  req, _ := http.NewRequest("POST", "/groceries", bytes.NewBuffer(payload))
  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusBadRequest {
    t.Errorf("Expected status 400, got %d", recorder.Code)
  }
}

func TestListGroceryItems(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(data.GroceryDB, models.GroceryItem{ID: 1, Name: "Milk", Count: 1, Category: "Dairy"})

  router := setupRouter()

  req, _ := http.NewRequest("GET", "/groceries", nil)

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", recorder.Code)
  }
}

func TestGetGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(data.GroceryDB, models.GroceryItem{ID: 1, Name: "Eggs", Count: 12, Category: "Dairy"})

  router := setupRouter()

  req, _ := http.NewRequest("GET", "/groceries/1", nil)

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", recorder.Code)
  }
}

func TestGetMissingItem(t *testing.T) {
  resetDatabase()

  router := setupRouter()

  req, _ := http.NewRequest("GET", "/groceries/99", nil)

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusNotFound {
    t.Errorf("Expected status 404, got %d", recorder.Code)
  }
}

func TestUpdateGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(data.GroceryDB, models.GroceryItem{ID: 1, Name: "Bread", Count: 1, Category: "Bakery"})

  router := setupRouter()

  payload := []byte(`{
    "name":"Whole Wheat Bread",
    "count":2,
    "category":"Bakery"
  }`)

  req, _ := http.NewRequest("PUT", "/groceries/1", bytes.NewBuffer(payload))
  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", recorder.Code)
  }
}

func TestDeleteGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(data.GroceryDB, models.GroceryItem{ID: 1, Name: "Apples", Count: 6, Category: "Fruit"})

  router := setupRouter()

  req, _ := http.NewRequest("DELETE", "/groceries/1", nil)

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", recorder.Code)
  }
}
