package integration

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/Nux-xader/go-rest-api/api/router"
	"github.com/Nux-xader/go-rest-api/internal/app/user"
	"github.com/Nux-xader/go-rest-api/internal/platform/database"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

var (
	app *fiber.App
	db  *gorm.DB
)

// TestMain runs before all tests in the package.
func TestMain(m *testing.M) {
	// Load environment variables from .env file
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for testing: %v", err)
	}

	// Initialize database connection
	var err error
	db, err = database.InitDB()
	if err != nil {
		log.Fatalf("Failed to connect to database for testing: %v", err)
	}

	// Run migrations
	if err := database.MigrateDB(db); err != nil {
		log.Fatalf("Failed to migrate database for testing: %v", err)
	}

	// Initialize Fiber app and router
	app = fiber.New()
	validate := validator.New()
	router.SetupAllRoutes(app, db, validate)

	// Run tests
	code := m.Run()

	// Teardown: Clean up resources
	clearUserTable()
	
	os.Exit(code)
}

// clearUserTable deletes all records from the users table.
func clearUserTable() {
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		log.Fatalf("Failed to clear users table: %v", err)
	}
}

func TestUserRegistration(t *testing.T) {
	// --- Successful Registration ---
	t.Run("Successful Registration", func(t *testing.T) {
		clearUserTable() // Clean up before the test
		defer clearUserTable()

		userPayload := map[string]string{
			"username": "testuser",
			"email":    "test@example.com",
			"password": "password123",
		}
		payloadBytes, _ := json.Marshal(userPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode, "Expected status 201 Created")
	})

	// --- Failed Registration (Duplicate Email) ---
	t.Run("Failed Registration with Duplicate Email", func(t *testing.T) {
		clearUserTable() // Clean up before the test
		// First, create a user to ensure there's a duplicate
		initialUser := user.User{Username: "originaluser", Email: "duplicate@example.com", Password: "password123"}
		db.Create(&initialUser)
		defer clearUserTable() // Clean up after the test

		userPayload := map[string]string{
			"username": "anotheruser",
			"email":    "duplicate@example.com", // Same email
			"password": "password456",
		}
		payloadBytes, _ := json.Marshal(userPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1) // Use -1 to prevent timeout
		assert.NoError(t, err)
		assert.Equal(t, http.StatusConflict, resp.StatusCode, "Expected status 409 Conflict for duplicate email")
	})

	// --- Failed Registration (Invalid Data) ---
	t.Run("Failed Registration with Invalid Data", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		userPayload := map[string]string{
			"username": "invaliduser",
			"email":    "not-an-email", // Invalid email format
			"password": "short",        // Password too short
		}
		payloadBytes, _ := json.Marshal(userPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "Expected status 400 Bad Request for invalid data")

		var body map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&body)
		assert.NoError(t, err)
		assert.Contains(t, body, "msg", "Response body should contain a msg key")
		assert.Contains(t, body["msg"], "Error:Field validation for", "Error message should indicate a validation failure")
	})
}

func TestUserLogin(t *testing.T) {
	// --- Successful Login ---
	t.Run("Successful Login", func(t *testing.T) {
		clearUserTable() // Clean up before the test
		// Setup: Create a user to log in with
		email := "login@example.com"
		password := "password123"
		
		// We need to create the user via the handler to ensure the password is hashed
		userPayload := map[string]string{"username": "loginuser", "email": email, "password": password}
		payloadBytes, _ := json.Marshal(userPayload)
		regReq := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
		regReq.Header.Set("Content-Type", "application/json")
		_, _ = app.Test(regReq) // Register the user
		defer clearUserTable()

		loginPayload := map[string]string{"email": email, "password": password}
		loginBytes, _ := json.Marshal(loginPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBytes))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for successful login")

		var body map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&body)
		assert.NoError(t, err)
		assert.Contains(t, body, "data", "Response body should contain a data key with the JWT token")
	})

	// --- Failed Login (Wrong Password) ---
	t.Run("Failed Login with Wrong Password", func(t *testing.T) {
		clearUserTable() // Clean up before the test
		// Setup: Create a user
		email := "wrongpass@example.com"
		password := "correctpassword"
		userPayload := map[string]string{"username": "wrongpassuser", "email": email, "password": password}
		payloadBytes, _ := json.Marshal(userPayload)
		regReq := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
		regReq.Header.Set("Content-Type", "application/json")
		_, _ = app.Test(regReq)
		defer clearUserTable()

		loginPayload := map[string]string{"email": email, "password": "wrongpassword"} // Incorrect password
		loginBytes, _ := json.Marshal(loginPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBytes))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for wrong password")
	})
}


// getAuthToken is a helper function to register and log in a user, then return the JWT token.
func getAuthToken(t *testing.T, username, email, password string) string {
	// Register user
	userPayload := map[string]string{"username": username, "email": email, "password": password}
	payloadBytes, _ := json.Marshal(userPayload)
	regReq := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payloadBytes))
	regReq.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(regReq)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode, "Expected status 201 Created for registration")

	// Login user
	loginPayload := map[string]string{"email": email, "password": password}
	loginBytes, _ := json.Marshal(loginPayload)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBytes))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, loginResp.StatusCode, "Expected status 200 OK for successful login")

	var body map[string]interface{}
	err = json.NewDecoder(loginResp.Body).Decode(&body)
	assert.NoError(t, err)
	return body["data"].(string)
}

func TestGetUserByID(t *testing.T) {
	// --- Successful Get User By ID ---
	t.Run("Successful Get User By ID", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		// Register a user to fetch
		username := "userforgetbyid"
		email := "getbyid@example.com"
		password := "password123"
		authToken := getAuthToken(t, username, email, password)

		// Get the user ID from the database after registration
		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		req := httptest.NewRequest(http.MethodGet, "/api/users/"+strconv.FormatUint(uint64(userID), 10), nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for GetUserByID")

		var body map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&body)
		assert.NoError(t, err)
		assert.Contains(t, body, "data", "Response body should contain a data key")
		userData := body["data"].(map[string]interface{})
		assert.Equal(t, float64(userID), userData["id"], "Expected matching user ID")
		assert.Equal(t, username, userData["username"], "Expected matching username")
		assert.Equal(t, email, userData["email"], "Expected matching email")
	})

	// --- Failed Get User By ID (User Not Found) ---
	t.Run("Failed Get User By ID - User Not Found", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		// Register a user to get an auth token
		authToken := getAuthToken(t, "tempuser", "temp@example.com", "password123")

		// Try to fetch a non-existent user ID
		nonExistentUserID := 99999
		req := httptest.NewRequest(http.MethodGet, "/api/users/"+strconv.Itoa(nonExistentUserID), nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Expected status 404 Not Found for non-existent user")
	})

	// --- Failed Get User By ID (Unauthorized) ---
	t.Run("Failed Get User By ID - Unauthorized", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		// Register a user to get a valid ID
		username := "unauthuser"
		email := "unauth@example.com"
		password := "password123"
		getAuthToken(t, username, email, password) // Register but don't use token

		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		req := httptest.NewRequest(http.MethodGet, "/api/users/"+strconv.FormatUint(uint64(userID), 10), nil)
		// No Authorization header

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
	})
}

func TestGetUserByUsername(t *testing.T) {
	// --- Successful Get User By Username ---
	t.Run("Successful Get User By Username", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "testusername"
		email := "testuser@example.com"
		password := "password123"
		authToken := getAuthToken(t, username, email, password)

		req := httptest.NewRequest(http.MethodGet, "/api/users/slug/"+username, nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for GetUserByUsername")

		var body map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&body)
		assert.NoError(t, err)
		assert.Contains(t, body, "data", "Response body should contain a data key")
		userData := body["data"].(map[string]interface{})
		assert.Equal(t, username, userData["username"], "Expected matching username")
		assert.Equal(t, email, userData["email"], "Expected matching email")
	})

	// --- Failed Get User By Username (User Not Found) ---
	t.Run("Failed Get User By Username - User Not Found", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		authToken := getAuthToken(t, "tempuser", "temp@example.com", "password123")
		nonExistentUsername := "nonexistentuser"

		req := httptest.NewRequest(http.MethodGet, "/api/users/slug/"+nonExistentUsername, nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Expected status 404 Not Found for non-existent username")
	})

	// --- Failed Get User By Username (Unauthorized) ---
	t.Run("Failed Get User By Username - Unauthorized", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "anotheruser"
		email := "another@example.com"
		password := "password123"
		getAuthToken(t, username, email, password)

		req := httptest.NewRequest(http.MethodGet, "/api/users/slug/"+username, nil)
		// No Authorization header

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
	})
}

func TestUpdateUser(t *testing.T) {
	// --- Successful Update User ---
	t.Run("Successful Update User", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "updateuser"
		email := "update@example.com"
		password := "password123"
		authToken := getAuthToken(t, username, email, password)

		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		updatedUsername := "newusername"
		updatedEmail := "newemail@example.com"
		updatedPassword := "newpassword123"

		updatePayload := map[string]string{
			"username": updatedUsername,
			"email":    updatedEmail,
			"password": updatedPassword,
		}
		payloadBytes, _ := json.Marshal(updatePayload)

		req := httptest.NewRequest(http.MethodPut, "/api/users/"+strconv.FormatUint(uint64(userID), 10), bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for UpdateUser")

		// Verify the user details have been updated in the database
		var fetchedUser user.User
		db.First(&fetchedUser, userID)
		assert.Equal(t, updatedUsername, fetchedUser.Username, "Username should be updated")
		assert.Equal(t, updatedEmail, fetchedUser.Email, "Email should be updated")
	})

	// --- Failed Update User (User Not Found) ---
	t.Run("Failed Update User - User Not Found", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		authToken := getAuthToken(t, "tempuser", "temp@example.com", "password123")
		nonExistentUserID := 99999

		updatePayload := map[string]string{
			"username": "nonexistent",
			"email":    "nonexistent@example.com",
			"password": "password123",
		}
		payloadBytes, _ := json.Marshal(updatePayload)

		req := httptest.NewRequest(http.MethodPut, "/api/users/"+strconv.Itoa(nonExistentUserID), bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Expected status 404 Not Found for non-existent user update")
	})

	// --- Failed Update User (Unauthorized) ---
	t.Run("Failed Update User - Unauthorized", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "unauthupdate"
		email := "unauthupdate@example.com"
		password := "password123"
		getAuthToken(t, username, email, password)

		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		updatePayload := map[string]string{
			"username": "newunauth",
			"email":    "newunauth@example.com",
			"password": "newpassword",
		}
		payloadBytes, _ := json.Marshal(updatePayload)

		req := httptest.NewRequest(http.MethodPut, "/api/users/"+strconv.FormatUint(uint64(userID), 10), bytes.NewReader(payloadBytes))
		req.Header.Set("Content-Type", "application/json")
		// No Authorization header

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
	})
}

func TestDeleteUser(t *testing.T) {
	// --- Successful Delete User ---
	t.Run("Successful Delete User", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "deleteuser"
		email := "delete@example.com"
		password := "password123"
		authToken := getAuthToken(t, username, email, password)

		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		req := httptest.NewRequest(http.MethodDelete, "/api/users/"+strconv.FormatUint(uint64(userID), 10), nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for DeleteUser")

		// Verify user is deleted
		var deletedUser user.User
		err = db.First(&deletedUser, userID).Error
		assert.Error(t, err, "Expected error when fetching deleted user")
		assert.Equal(t, gorm.ErrRecordNotFound, err, "Expected record not found error")
	})

	// --- Failed Delete User (User Not Found) ---
	t.Run("Failed Delete User - User Not Found", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		authToken := getAuthToken(t, "tempuser", "temp@example.com", "password123")
		nonExistentUserID := 99999

		req := httptest.NewRequest(http.MethodDelete, "/api/users/"+strconv.Itoa(nonExistentUserID), nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode, "Expected status 500 Internal Server Error for non-existent user delete")
	})

	// --- Failed Delete User (Unauthorized) ---
	t.Run("Failed Delete User - Unauthorized", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		username := "unauthdelete"
		email := "unauthdelete@example.com"
		password := "password123"
		getAuthToken(t, username, email, password)

		var registeredUser user.User
		db.Where("email = ?", email).First(&registeredUser)
		userID := registeredUser.ID

		req := httptest.NewRequest(http.MethodDelete, "/api/users/"+strconv.FormatUint(uint64(userID), 10), nil)
		// No Authorization header

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
	})
}

func TestGetAllUsers(t *testing.T) {
	// --- Successful Get All Users ---
	t.Run("Successful Get All Users", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		// Register a few users
		getAuthToken(t, "user1", "user1@example.com", "password123")
		getAuthToken(t, "user2", "user2@example.com", "password123")
		getAuthToken(t, "user3", "user3@example.com", "password123")

		// Get an auth token from one of the users to make an authorized request
		authToken := getAuthToken(t, "user4", "user4@example.com", "password123")

		req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for GetAllUsers")

		var body map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&body)
		assert.NoError(t, err)
		assert.Contains(t, body, "data", "Response body should contain a data key")
		usersData := body["data"].([]interface{})
		assert.Len(t, usersData, 4, "Expected 4 users in the response") // Including user4
	})

	// --- Failed Get All Users (Unauthorized) ---
	t.Run("Failed Get All Users - Unauthorized", func(t *testing.T) {
		clearUserTable()
		defer clearUserTable()

		getAuthToken(t, "user5", "user5@example.com", "password123")

		req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		// No Authorization header

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
	})
}
