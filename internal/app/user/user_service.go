package user

import (
	"errors"
	"log" // Add import for logging

	"github.com/Nux-xader/go-rest-api/api/middleware"
	"golang.org/x/crypto/bcrypt"
)

// UserService defines the interface for the User service layer.
type UserService interface {
	CreateUser(user *User) error
	GetUserByID(id uint) (*User, error)
	GetUserByUsername(username string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(user *User) error
	DeleteUser(id uint) error
	GetAllUsers() ([]User, error)
	VerifyCredentials(email, password string) (*User, error)
	Login(email, password string) (*User, string, error)
}

// userService is a concrete implementation of UserService.
type userService struct {
	repo UserRepository
}

// NewUserService creates a new instance of UserService.
func NewUserService(repo UserRepository) UserService {
	return &userService{repo: repo}
}

// CreateUser creates a new user, and hashing password.
func (s *userService) CreateUser(user *User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return s.repo.CreateUser(user)
}

// GetUserByID retrieves a user by ID.
func (s *userService) GetUserByID(id uint) (*User, error) {
	return s.repo.GetUserByID(id)
}

// GetUserByUsername retrieves a user by username.
func (s *userService) GetUserByUsername(username string) (*User, error) {
	return s.repo.GetUserByUsername(username)
}

// GetUserByEmail retrieves a user by email.
func (s *userService) GetUserByEmail(email string) (*User, error) {
	return s.repo.GetUserByEmail(email)
}

// UpdateUser updates a user, hashing the password if changed.
func (s *userService) UpdateUser(user *User) error {
	// Check if user exists before attempting to update
	existingUser, err := s.repo.GetUserByID(user.ID)
	if err != nil {
		return err // User not found or other repository error
	}

	// Update fields that are allowed to be changed
	existingUser.Username = user.Username
	existingUser.Email = user.Email
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	existingUser.Password = string(hashedPassword)

	return s.repo.UpdateUser(existingUser)
}

// DeleteUser deletes a user by ID.
func (s *userService) DeleteUser(id uint) error {
	return s.repo.DeleteUser(id)
}

// GetAllUsers retrieves all users.
func (s *userService) GetAllUsers() ([]User, error) {
	return s.repo.GetAllUsers()
}

// VerifyCredentials verifies user credentials.
func (s *userService) VerifyCredentials(email, password string) (*User, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token.
func (s *userService) Login(email, password string) (*User, string, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		log.Printf("Login failed: user with email '%s' not found or database error: %v", email, err)
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		log.Printf("Login failed for user with email '%s': invalid credentials: %v", email, err)
		return nil, "", errors.New("invalid credentials")
	}

	token, err := middleware.GenerateToken(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
