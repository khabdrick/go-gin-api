Have you ever found yourself rummaging through the fridge, trying to figure out what groceries you have and what you need to buy?

Okay, maybe this isn't a super serious problem, but what better way to manage this chore than by building a web API? In this guide, we'll develop a Go and Gin API for grocery management.

If you're new to API lingo, CRUD might sound a bit... well, crude. However, it's a fundamental concept! CRUD stands for create, read, update, and delete. These represent the basic operations you'll need for persistent storage. Much of the internet can be modeled this way.

Gin is a blazing-fast web framework for Go. In addition to its performance, Gin is known for ease of integration with middleware like logging and error handling. Beyond that, it's concise and intuitive, so it's approachable as a newcomer.

By the end of this Go/Gin tutorial, you'll have a fully-functional API capable of managing your grocery list, all built with Go and Gin.

## Setting up your Go development environment

Let's get the ball rolling by ensuring our local machine is dressed up for the Go party. If you're used to programming in other languages, setting up Go will feel familiar.

### Installing Go

To begin, head over to the official Go downloads page and grab the installer for your operating system. Run it, and within a few clicks, you'll have Go installed.

You can verify Go is installed by checking the version. In your command line, run the following:

```bash
go version
```

On my machine, this returns the following:

```bash
go version go1.20.4 darwin/arm64
```

### Installing Gin

We'll use the Gin web framework for this project, and you can install it with Go's built-in package manager. First, create a new directory to house the REST API we'll create:

```bash
mkdir go-gin-api
```

You can substitute `go-gin-api` with whatever you'd like to name the project. Next, cd into the directory and initialize a new Go project:

```bash
go mod init go-gin-api
```

Again, you can substitute `go-gin-api` here for your chosen name. Lastly, install Gin:

```bash
go get -u github.com/gin-gonic/gin
```

## Designing the grocery inventory model

Before we jump into all the routing and handling magic, let's lay down the foundation. The core of our grocery management REST API lies in how we represent a grocery item. Like all object-oriented
programming, we'll represent a concept with an object, or model. It's a bit more involved than scribbling items on a piece of paper, but this is the digital age!

Our "Grocery Item" model will have three attributes: name, count, and category. For the sake of this project, we'll store our objects in an in-memory array instead of a database. If you're
looking to scale this or have better persistence, then consider replacing it with a SQL database.

First, create a directory named `models` in the root of your project. In this directory, create a file titled `groceryItem.go`. In this file, we’ll write the model:

```go
package models

type GroceryItem struct {
  ID       int    `json:"id"`
  Name     string `json:"name"`
  Count    int    `json:"count"`
  Category string `json:"category"`
}
```

Next, create a directory called `data` in the root of your repo. In this directory, create a file called `store.go`. In this file, we'll set up our array that stores GroceryItems.

```go
package data

import "go-gin-api/models"

// Our in-memory 'database' of grocery items.
var GroceryDB = []models.GroceryItem{}

// A simple counter for our IDs, to simulate auto-increment since we're not using a real DB.
var IDCounter = 1
```

With our model and data store in place, we can move on to accepting incoming web requests!

## Building the CRUD endpoints

Before writing the code to handle data, create a file named `main.go` in the root of your project that will serve as an entry point for incoming requests. Here's what we'll start with:

```go
package main

import (
  "go-gin-api/handlers"
  "github.com/gin-gonic/gin"
)

func main() {
  r := gin.Default()

  // Register the route to our handler function
  r.POST("/groceries", handlers.AddGroceryItem)

  r.Run() // default listens on :8080
}
```

This file imports our handlers package, which we'll write next, as well as the gin web framework. In the main function, we create a route to handle POST requests to the `/groceries` endpoint and set the handler to a file we'll create next.

### Create

Let's start by ensuring our digital pantry can receive new stock (or, in layman's terms, add items to the data store).

We'll use a POST request to /groceries to symbolize the addition of a new item. It's intuitive and in line with common REST practices. We also want to ensure that the data coming in is not only readable but also valid. This includes making sure essential fields are filled and that the data types are correct. Once we've done that, we'll construct a new grocery item and append it to our in-memory database.

Create a new directory in the root of your project named `handlers`, and in it, create a file called `groceryHandlers.go`. Here's what we'll start with:

```go
package handlers

import (
  "net/http"
  "strconv"
  "go-gin-api/data"
  "go-gin-api/models"

  "github.com/gin-gonic/gin"
)

func AddGroceryItem(c *gin.Context) {
  var newItem models.GroceryItem

  if err := c.ShouldBindJSON(&newItem); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
  }

  // Assign a new ID and append to the database
  newItem.ID = data.IDCounter
  data.GroceryDB = append(data.GroceryDB, newItem)
  data.IDCounter++

  c.JSON(http.StatusCreated, newItem)
}
```

With this code, our API can now accept new grocery items and give them a unique ID.

### Read

Storing information about grocery items isn't particularly useful if we can't retrieve it. Next, we'll create the endpoints for reading grocery items from the system. First, we'll define an endpoint to fetch the details of a specific grocery item, and then we'll define an endpoint
to list all grocery items.

To get a specific item, we'll set up a GET request to /groceries/:id, where :id is a dynamic parameter representing the unique ID of the grocery item.

In your `main.go` file, you will insert additional routes for these two endpoints. Append the following code in this file below your first route:

```go
  // New GET routes
  r.GET("/groceries", handlers.ListGroceryItems)
  r.GET("/groceries/:id", handlers.GetGroceryItem)
```

Next, we'll add our handler function code to `handlers/groceryHandlers.go`. In this file, add the following functions:

```go
// Fetch a specific grocery item by ID
func GetGroceryItem(c *gin.Context) {
  id, _ := strconv.Atoi(c.Param("id"))

  for _, item := range data.GroceryDB {
    if item.ID == id {
      c.JSON(http.StatusOK, item)
      return
    }
  }

  c.JSON(http.StatusNotFound, gin.H{"message": "Item not found"})
}

// List all grocery items
func ListGroceryItems(c *gin.Context) {
  c.JSON(http.StatusOK, data.GroceryDB)
}
```

With these routes in place, we can now fetch individual items by their ID or get a comprehensive list of all items.

### Update

When it comes to updating, we need to ensure we're pinpointing the right item and making the intended modifications.

A PUT request to /groceries/:id follows best practices. The :id parameter will identify the item we intend to update. Our handler will locate the item by its ID in our in-memory datastore,
and then update the relevant fields based on the provided input.

In `main.go`, add the new route:

```go
  r.PUT("/groceries/:id", handlers.UpdateGroceryItem)
```

Next, we'll add the handler for this endpoint to `handlers/groceryHandlers.go`. Add the following
function to the file:

```go
// Update a specific grocery item by ID
func UpdateGroceryItem(c *gin.Context) {
  id, _ := strconv.Atoi(c.Param("id"))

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
```

With this PUT endpoint, we can now modify an item's name, count, or category based on its ID. Remember, while our in-memory database makes the process straightforward, using a real database will
likely introduce additional complexities.

### Delete

Building an endpoint to allow deletion of a grocery item is pretty straightforward.

For deletion, a DELETE request to /groceries/:id follows best practices. As before, the :id parameter will point us to the item that's up for removal. The handler will simply identify the item by its ID in our in-memory database and remove it.

First, add the new route. In `main.go`, add the following to the list of routes:

```go
  // New DELETE route
  r.DELETE("/groceries/:id", handlers.DeleteGroceryItem)
```

Next, we'll add the new handler. In `handlers/groceryHandlers.go`, add the following new function:

```go
// Delete a specific grocery item by ID
func DeleteGroceryItem(c *gin.Context) {
  id, _ := strconv.Atoi(c.Param("id"))

  for index, item := range data.GroceryDB {
    if item.ID == id {
      // Remove item from our "database"
      data.GroceryDB = append(data.GroceryDB[:index], data.GroceryDB[index+1:]...)
      c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully"})
      return
    }
  }

  c.JSON(http.StatusNotFound, gin.H{"message": "Item not found"})
}
```

## Running the application

Now that all the CRUD operations are in place, it's time to give our grocery application a spin.

You can start the application by running the following:

```bash
go run main.go
```

This command compiles and starts your application. If everything is configured correctly, you will see a message stating that your server is running:

```bash
[GIN-debug] Listening and serving HTTP on :8080
```

You can now use your browser, CURL, or a tool like postman to try the app for yourself!

## Testing the API

Go includes a built-in testing package, and Gin works well with it. In this section, we’ll write tests that cover the full lifecycle of our grocery REST API, from creating records to deleting them.

First, create a new file inside the `handlers` directory called `groceryHandlers_test.go`.

We’ll start by setting up a test router and a helper function that resets our in-memory database before each test run:

```go
package handlers

import (
  "bytes"
  "encoding/json"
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
```

This gives us a clean test environment and registers all the routes we want to verify.

### Testing create

Let’s start by testing the POST endpoint. Add the following test to ensure a grocery item can be created successfully:

```go
func TestAddGroceryItem(t *testing.T) {
  resetDatabase()
  router := setupRouter()

  payload := []byte(`{
    "name":"Rice",
    "count":2,
    "category":"Grains"
  }`)

  req, _ := http.NewRequest(
    "POST",
    "/groceries",
    bytes.NewBuffer(payload),
  )

  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusCreated {
    t.Errorf("Expected status 201, got %d", recorder.Code)
  }
}
```

This test checks that the API can create a new grocery item. It sends a POST request with JSON data to the `/groceries` endpoint and records the response. The test passes only if the server returns a 201 status code, meaning the item was created successfully.

We should also test invalid payloads:

```go
func TestAddInvalidGroceryItem(t *testing.T) {
  resetDatabase()
  router := setupRouter()

  payload := []byte(`{
    "name":"Rice",
    "count":"two"
  }`)

  req, _ := http.NewRequest(
    "POST",
    "/groceries",
    bytes.NewBuffer(payload),
  )

  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusBadRequest {
    t.Errorf("Expected status 400, got %d", recorder.Code)
  }
}
```

This test checks how the API handles invalid input. It sends a POST request where the `count` field is a string instead of a number. The test passes only if the server returns a 400 status code, meaning the request was rejected.

### Testing read

Next, let’s verify our GET endpoints. First, test fetching all grocery items:

```go
func TestListGroceryItems(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(
    data.GroceryDB,
    models.GroceryItem{
      ID:1,
      Name:"Milk",
      Count:1,
      Category:"Dairy",
    },
  )

  router := setupRouter()

  req, _ := http.NewRequest(
    "GET",
    "/groceries",
    nil,
  )

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected 200, got %d", recorder.Code)
  }
}
```

Now let’s test fetching a single item by ID:

```go
func TestGetGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(
    data.GroceryDB,
    models.GroceryItem{
      ID:1,
      Name:"Eggs",
      Count:12,
      Category:"Dairy",
    },
  )

  router := setupRouter()

  req, _ := http.NewRequest(
    "GET",
    "/groceries/1",
    nil,
  )

  recorder := httptest.NewRecorder()
  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected 200, got %d", recorder.Code)
  }
}
```

And for missing records:

```go
func TestGetMissingItem(t *testing.T) {
  resetDatabase()

  router := setupRouter()
  req, _ := http.NewRequest(
    "GET",
    "/groceries/99",
    nil,
  )

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusNotFound {
    t.Errorf("Expected 404, got %d", recorder.Code)
  }
}
```

With these tests, we have covered our read operations.

### Testing update

Now let’s verify our PUT endpoint works correctly.

Add this test:

```go
func TestUpdateGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(
    data.GroceryDB,
    models.GroceryItem{
      ID:1,
      Name:"Bread",
      Count:1,
      Category:"Bakery",
    },
  )

  router := setupRouter()

  payload := []byte(`{
    "name":"Whole Wheat Bread",
    "count":2,
    "category":"Bakery"
  }`)

  req, _ := http.NewRequest(
    "PUT",
    "/groceries/1",
    bytes.NewBuffer(payload),
  )

  req.Header.Set("Content-Type", "application/json")

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected 200, got %d", recorder.Code)
  }
}
```

This test checks if an existing grocery item can be updated. It first adds a sample item to the database, then sends a PUT request to update that item with new values. The test passes only if the server returns a 200 status code, meaning the update was successful.

### Testing delete

Finally, let’s verify deletion:

```go
func TestDeleteGroceryItem(t *testing.T) {
  resetDatabase()

  data.GroceryDB = append(
    data.GroceryDB,
    models.GroceryItem{
      ID:1,
      Name:"Apples",
      Count:6,
      Category:"Fruit",
    },
  )

  router := setupRouter()

  req, _ := http.NewRequest(
    "DELETE",
    "/groceries/1",
    nil,
  )

  recorder := httptest.NewRecorder()

  router.ServeHTTP(recorder, req)

  if recorder.Code != http.StatusOK {
    t.Errorf("Expected 200, got %d", recorder.Code)
  }
}
```

At this point, we have tested all four CRUD operations.

### Running the test suite

To run all tests in the project, execute:

```bash
go test ./...
```

If everything passes, you should see output similar to:

```bash
ok  	go-gin-api/handlers	0.005s
```

### Testing response bodies

Beyond status codes, you can also verify response content. For example, after creating an item, you can inspect the JSON response:

```go
var item map[string]interface{}

json.Unmarshal(
  recorder.Body.Bytes(),
  &item,
)

if item["name"] != "Rice" {
  t.Errorf("Unexpected item name")
}
```

This helps confirm the returned payload is correct, not just the status code.

With a full test suite in place, your API is much more dependable.

As the project grows, you may want to explore table-driven tests, or mocking a real database once you move beyond the in-memory store. For now though, you have a fully tested Go and Gin CRUD application. That is a strong foundation for building larger APIs.

## Go/Gin API documentation

Now that our CRUD endpoints are in place, it can be helpful to document the API directly in the codebase.

In-code API documentation makes your handlers easier to understand, helps collaborators work with the project, and can even generate interactive API documentation with tools like Swagger.

For Gin, a popular option is Swagger via the `swaggo` package.

To begin, install the required dependencies:

```bash
go get -u github.com/swaggo/swag/cmd/swag
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files
```

Next, add general API metadata near the top of your `main.go` file above the `main()` function:

```go
package main

// @title Grocery Management API
// @version 1.0
// @description A simple CRUD API for managing grocery inventory.
// @host localhost:8080
// @BasePath /

import (
  "go-gin-api/handlers"
  "github.com/gin-gonic/gin"
)

func main() {
  r := gin.Default()

  r.POST("/groceries", handlers.AddGroceryItem)
  r.GET("/groceries", handlers.ListGroceryItems)
  r.GET("/groceries/:id", handlers.GetGroceryItem)
  r.PUT("/groceries/:id", handlers.UpdateGroceryItem)
  r.DELETE("/groceries/:id", handlers.DeleteGroceryItem)

  r.Run()
}
```

This provides high-level metadata about the API.

Next, we can document an individual endpoint. Update the `AddGroceryItem` handler in `handlers/groceryHandlers.go` like this:

```go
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
  // ...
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
  // ...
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
  // ...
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
  // ...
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
  // ...
}
```

These annotations describe what the endpoint does, what input it expects, and what responses it returns.

You can do the same for your GET, PUT, and DELETE handlers. Once your annotations are in place, generate the Swagger docs by running:

```bash
swag init
```

This creates a `docs` directory with generated API documentation.

To serve the Swagger UI in your application, update `main.go` imports:

```go
import (
  "go-gin-api/handlers"

  swaggerFiles "github.com/swaggo/files"
  ginSwagger "github.com/swaggo/gin-swagger"
  _  "go-gin-api/docs"

  "github.com/gin-gonic/gin"
)
```

Then add this route inside `main()`:

```go
r.GET(
  "/swagger/*any",
  ginSwagger.WrapHandler(swaggerFiles.Handler),
)
```

Now start the application:

```bash
go run main.go
```

And visit:

```bash
http://localhost:8080/swagger/index.html
```

![Go and Gin API documentation](statamic://asset::assets::posts/go-and-gin-api/gin-api-docs.png)
You should see interactive API documentation generated directly from your code.

With in-code documentation in place, your project becomes easier to maintain, easier to share, and much more approachable as the API grows.

## Go and Gin API next steps

In this article, we've walked through how to build, test, and document a performant Go and Gin API that keeps track of your grocery inventory! 

While limited in scope, this represents solving a very real problem. If you're interested in scaling the application beyond this initial scope, consider [adding a database](https://www.honeybadger.io/blog/how-to-create-crud-application-with-golang-and-mysql/), expanding on error validation, and even expanding on the test coverage! Have fun exploring Go and Gin!