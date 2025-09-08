package user

import (
	"errors" // Add import for errors
	"fmt"
	"log"

	"gorm.io/gorm"
)

// UserRepository defines the interface for User storage operations.
type UserRepository interface {
	CreateUser(user *User) error
	GetUserByID(id uint) (*User, error)
	GetUserByUsername(username string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(user *User) error
	DeleteUser(id uint) error
	GetAllUsers() ([]User, error)
}

// userRepository is a concrete implementation of UserRepository.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepository.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// CreateUser adds a new user to the database.
func (r *userRepository) CreateUser(user *User) error {
	result := r.db.Create(user)
	if result.Error != nil {
		log.Printf("Error creating user: %v", result.Error)
		return fmt.Errorf("failed to create user: %w", result.Error)
	}
	log.Printf("User created successfully: %s", user.Username)
	return nil
}

// GetUserByID retrieves a user by ID.
func (r *userRepository) GetUserByID(id uint) (*User, error) {
	user := &User{}
	result := r.db.First(user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to retrieve user by ID: %w", result.Error)
	}
	return user, nil
}

// GetUserByUsername retrieves a user by username.
func (r *userRepository) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	result := r.db.Where("username = ?", username).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Printf("User '%s' not found.", username)
			return nil, fmt.Errorf("user with username '%s' not found", username)
		}
		log.Printf("Error getting user by username '%s': %v", username, result.Error)
		return nil, fmt.Errorf("failed to retrieve user by username: %w", result.Error)
	}
	log.Printf("User '%s' found: %+v", username, user)
	return user, nil
}

// GetUserByEmail retrieves a user by email.
func (r *userRepository) GetUserByEmail(email string) (*User, error) {
	user := &User{}
	result := r.db.Where("email = ?", email).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Printf("User with email '%s' not found.", email)
			return nil, fmt.Errorf("user with email '%s' not found", email)
		}
		log.Printf("Error getting user by email '%s': %v", email, result.Error)
		return nil, fmt.Errorf("failed to retrieve user by email: %w", result.Error)
	}
	log.Printf("User with email '%s' found: %+v", email, user)
	return user, nil
}

// UpdateUser updates user information in the database.
func (r *userRepository) UpdateUser(user *User) error {
	result := r.db.Save(user)
	if result.Error != nil {
		return fmt.Errorf("failed to update user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found for update", user.ID)
	}
	return nil
}

// DeleteUser deletes a user from the database by ID.
func (r *userRepository) DeleteUser(id uint) error {
	result := r.db.Delete(&User{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found for deletion", id)
	}
	return nil
}

// GetAllUsers retrieves all users from the database.
func (r *userRepository) GetAllUsers() ([]User, error) {
	var users []User
	result := r.db.Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve all users: %w", result.Error)
	}
	return users, nil
}
