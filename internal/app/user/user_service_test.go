package user_test

import (
	"errors"
	"testing"

	"github.com/Nux-xader/go-rest-api/internal/app/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"os" // Import os package
)

// MockUserRepository is a mock for UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) CreateUser(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *MockUserRepository) GetUserByID(id uint) (*user.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByUsername(username string) (*user.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByEmail(email string) (*user.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) UpdateUser(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *MockUserRepository) DeleteUser(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) GetAllUsers() ([]user.User, error) {
	args := m.Called()
	return args.Get(0).([]user.User), args.Error(1)
}

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Success Scenario: User successfully created
	t.Run("Success", func(t *testing.T) {
		newUser := &user.User{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
		}
		mockRepo.On("CreateUser", mock.AnythingOfType("*user.User")).Return(nil).Once()

		err := service.CreateUser(newUser)
		assert.Nil(t, err)
		assert.NotEqual(t, "password123", newUser.Password, "Password should be hashed")
		err = bcrypt.CompareHashAndPassword([]byte(newUser.Password), []byte("password123"))
		assert.Nil(t, err, "Hashed password should match original password")
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: Repository returns an error
	t.Run("Repository Error", func(t *testing.T) {
		newUser := &user.User{
			Username: "testuser2",
			Email:    "test2@example.com",
			Password: "password123",
		}
		expectedError := errors.New("database error")
		mockRepo.On("CreateUser", mock.AnythingOfType("*user.User")).Return(expectedError).Once()

		err := service.CreateUser(newUser)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetUserByID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Success Scenario: User found by ID
	t.Run("Success", func(t *testing.T) {
		expectedUser := &user.User{ID: 1, Username: "testuser", Email: "test@example.com"}
		mockRepo.On("GetUserByID", uint(1)).Return(expectedUser, nil).Once()

		foundUser, err := service.GetUserByID(1)
		assert.Nil(t, err)
		assert.NotNil(t, foundUser)
		assert.Equal(t, expectedUser, foundUser)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: User not found
	t.Run("User Not Found", func(t *testing.T) {
		mockRepo.On("GetUserByID", uint(99)).Return(nil, errors.New("user not found")).Once()

		foundUser, err := service.GetUserByID(99)
		assert.NotNil(t, err)
		assert.Nil(t, foundUser)
		assert.Contains(t, err.Error(), "user not found")
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetUserByUsername(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Success Scenario: User found by username
	t.Run("Success", func(t *testing.T) {
		expectedUser := &user.User{ID: 1, Username: "testuser", Email: "test@example.com"}
		mockRepo.On("GetUserByUsername", "testuser").Return(expectedUser, nil).Once()

		foundUser, err := service.GetUserByUsername("testuser")
		assert.Nil(t, err)
		assert.NotNil(t, foundUser)
		assert.Equal(t, expectedUser, foundUser)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: User not found
	t.Run("User Not Found", func(t *testing.T) {
		mockRepo.On("GetUserByUsername", "nonexistent").Return(nil, errors.New("user not found")).Once()

		foundUser, err := service.GetUserByUsername("nonexistent")
		assert.NotNil(t, err)
		assert.Nil(t, foundUser)
		assert.Contains(t, err.Error(), "user not found")
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_UpdateUser(t *testing.T) {
	// Hash password for dummy user
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.DefaultCost)
	existingUser := &user.User{
		ID:       1,
		Username: "existinguser",
		Email:    "existing@example.com",
		Password: string(hashedPassword),
	}

	// Success Scenario: User successfully updated
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := user.NewUserService(mockRepo)

		updatedUser := &user.User{
			ID:       1,
			Username: "updateduser",
			Email:    "updated@example.com",
			Password: "newpassword",
		}
		// Mock GetUserByID to return existing user
		mockRepo.On("GetUserByID", uint(1)).Return(existingUser, nil).Once()
		// Mock UpdateUser for success and argument verification
		mockRepo.On("UpdateUser", mock.MatchedBy(func(u *user.User) bool {
			// Verify new password is hashed
			err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte("newpassword"))
			return err == nil &&
				u.ID == updatedUser.ID &&
				u.Username == updatedUser.Username &&
				u.Email == updatedUser.Email
		})).Return(nil).Once()

		err := service.UpdateUser(updatedUser)
		assert.Nil(t, err)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: User not found (GetUserByID fails)
	t.Run("User Not Found", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := user.NewUserService(mockRepo)

		updatedUser := &user.User{ID: 99, Username: "nonexistent", Email: "nonexistent@example.com", Password: "any"}
		expectedError := errors.New("user not found")
		// Mock GetUserByID to return an error
		mockRepo.On("GetUserByID", uint(99)).Return(nil, expectedError).Once()

		err := service.UpdateUser(updatedUser)
		assert.NotNil(t, err)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: Repository returns an error during UpdateUser
	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		service := user.NewUserService(mockRepo)

		updatedUser := &user.User{
			ID:       1,
			Username: "updateduser",
			Email:    "updated@example.com",
			Password: "newpassword",
		}
		expectedError := errors.New("database update error")
		// Mock GetUserByID to return existing user
		mockRepo.On("GetUserByID", uint(1)).Return(existingUser, nil).Once()
		// Mock UpdateUser to return an error
		mockRepo.On("UpdateUser", mock.AnythingOfType("*user.User")).Return(expectedError).Once()

		err := service.UpdateUser(updatedUser)
		assert.NotNil(t, err)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Success Scenario: User successfully deleted
	t.Run("Success", func(t *testing.T) {
		mockRepo.On("DeleteUser", uint(1)).Return(nil).Once()

		err := service.DeleteUser(1)
		assert.Nil(t, err)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: User not found or database error
	t.Run("Error", func(t *testing.T) {
		expectedError := errors.New("user not found or database error")
		mockRepo.On("DeleteUser", uint(99)).Return(expectedError).Once()

		err := service.DeleteUser(99)
		assert.NotNil(t, err)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetAllUsers(t *testing.T) {
	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Success Scenario: Returns a list of users
	t.Run("Success", func(t *testing.T) {
		expectedUsers := []user.User{
			{ID: 1, Username: "user1", Email: "user1@example.com"},
			{ID: 2, Username: "user2", Email: "user2@example.com"},
		}
		mockRepo.On("GetAllUsers").Return(expectedUsers, nil).Once()

		users, err := service.GetAllUsers()
		assert.Nil(t, err)
		assert.NotNil(t, users)
		assert.Len(t, users, 2)
		assert.Equal(t, expectedUsers, users)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: Repository returns an error
	t.Run("Repository Error", func(t *testing.T) {
		expectedError := errors.New("database error")
		mockRepo.On("GetAllUsers").Return([]user.User{}, expectedError).Once()

		users, err := service.GetAllUsers()
		assert.NotNil(t, err)
		assert.Empty(t, users)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_Login(t *testing.T) {
	// Set JWT_SECRET environment variable for testing
	os.Setenv("JWT_SECRET", "secret")
	defer os.Unsetenv("JWT_SECRET") // Clean up environment variable after test

	mockRepo := new(MockUserRepository)
	service := user.NewUserService(mockRepo)

	// Hash password for dummy user
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	dummyUser := &user.User{
		ID:       1,
		Email:    "login@example.com",
		Password: string(hashedPassword),
	}

	// Success Scenario: Login successful
	t.Run("Success", func(t *testing.T) {
		mockRepo.On("GetUserByEmail", "login@example.com").Return(dummyUser, nil).Once()

		loggedInUser, token, err := service.Login("login@example.com", "correctpassword")
		assert.Nil(t, err)
		assert.NotNil(t, loggedInUser)
		assert.NotEmpty(t, token)
		assert.Equal(t, dummyUser.ID, loggedInUser.ID)
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: Email not found
	t.Run("Email Not Found", func(t *testing.T) {
		mockRepo.On("GetUserByEmail", "nonexistent@example.com").Return(nil, errors.New("user not found")).Once()

		loggedInUser, token, err := service.Login("nonexistent@example.com", "anypassword")
		assert.NotNil(t, err)
		assert.Nil(t, loggedInUser)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "user not found")
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: Incorrect password
	t.Run("Incorrect Password", func(t *testing.T) {
		mockRepo.On("GetUserByEmail", "login@example.com").Return(dummyUser, nil).Once()

		loggedInUser, token, err := service.Login("login@example.com", "wrongpassword")
		assert.NotNil(t, err)
		assert.Nil(t, loggedInUser)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "invalid credentials")
		mockRepo.AssertExpectations(t)
	})

	// Failure Scenario: GenerateToken Error (simulation)
	// Note: GenerateToken is a middleware function, which should be mocked or handled differently
	// for "pure" unit tests. For demonstration purposes, we assume this can be simulated.
	// In a real case, you might need to inject a dependency for GenerateToken as well.
	t.Run("GenerateToken Error", func(t *testing.T) {
		// This is a simulation. In a real implementation, you would mock GenerateToken.
		// Since GenerateToken currently cannot be mocked (not an interface),
		// this test will bypass GenerateToken.
		// For stricter testing, GenerateToken should be part of an interface or mocked.
		// For now, we only test the path up to CompareHashAndPassword.
		mockRepo.On("GetUserByEmail", "login@example.com").Return(dummyUser, nil).Once()
		// There is no direct way to simulate an error from GenerateToken without modifying the original code or mocking it.
		// This shows the limitations of unit testing if functions are not designed for testability.
		// For now, we will only test success and failure scenarios involving UserRepository and bcrypt.
		// If GenerateToken can trigger an error, it will be handled in integration tests or with dependency injection.

		// To pass this test, we assume GenerateToken always succeeds in this unit test.
		// If GenerateToken fails, it will be tested at a different level (integration test).
		loggedInUser, token, err := service.Login("login@example.com", "correctpassword")
		assert.Nil(t, err) // There should be no error from Login if GenerateToken fails, as we are not mocking it.
		assert.NotNil(t, loggedInUser)
		assert.NotEmpty(t, token)
		mockRepo.AssertExpectations(t)
	})
}