package handler

import (
	"strconv"
	"strings"

	"github.com/Nux-xader/go-rest-api/api/dto"
	"github.com/Nux-xader/go-rest-api/internal/app/user"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// UserHandler struct manages HTTP requests related to the User entity.
type UserHandler struct {
	service  user.UserService
	validate *validator.Validate
}

// NewUserHandler creates a new instance of UserHandler.
func NewUserHandler(repo user.UserRepository, validate *validator.Validate) *UserHandler {
	return &UserHandler{
		service:  user.NewUserService(repo),
		validate: validate,
	}
}

// @Summary Register new user
// @Description Register a new user with the provided data
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body dto.UserData true "User data for registration"
// @Success 201 {object} dto.JSON
// @Failure 400 {object} dto.JSON
// @Failure 409 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /register [post]
func (h *UserHandler) Register(c *fiber.Ctx) error {
	var newUser dto.UserData
	if err := c.BodyParser(&newUser); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid request body"},
		)
	}

	if err := h.validate.Struct(newUser); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: err.Error()},
		)
	}

	if err := h.service.CreateUser(&user.User{
		Username: newUser.Username,
		Email:    newUser.Email,
		Password: newUser.Password,
	}); err != nil {
		// Check for duplicate key violation
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			return c.Status(fiber.StatusConflict).JSON(
				dto.JSON{Msg: "User with this email or username already exists"},
			)
		}
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: err.Error()},
		)
	}

	return c.Status(fiber.StatusCreated).JSON(
		dto.JSON{Msg: "success"},
	)
}

// @Summary User login
// @Description Authenticates a user and returns a JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body dto.UserLogin true "User Username and Password"
// @Success 200 {object} dto.JSON{data=string}
// @Failure 400 {object} dto.JSON
// @Failure 401 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /login [post]
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req dto.UserLogin
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid request body"},
		)
	}

	_, token, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		if err.Error() == "invalid credentials" || strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusUnauthorized).JSON(
				dto.JSON{Msg: "Invalid credentials"},
			)
		}
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.JSON{Msg: "Failed to login"},
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success", Data: token},
	)
}

// @Summary Get user by ID
// @Description Retrieves user details by unique ID
// @Tags Users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dto.JSON{data=dto.UserDetail}
// @Failure 400 {object} dto.JSON
// @Failure 404 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid user ID"},
		)
	}

	foundUser, err := h.service.GetUserByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(
			dto.JSON{Msg: "User not found"},
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success", Data: dto.UserDetail{
			ID:        foundUser.ID,
			Username:  foundUser.Username,
			Email:     foundUser.Email,
			CreatedAt: foundUser.CreatedAt,
			UpdatedAt: foundUser.UpdatedAt,
		}},
	)
}

// @Summary Get user by username
// @Description Retrieves user details by username
// @Tags Users
// @Produce json
// @Param username path string true "User Username"
// @Success 200 {object} dto.JSON{data=dto.UserDetail}
// @Failure 400 {object} dto.JSON
// @Failure 404 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /users/slug/{username} [get]
func (h *UserHandler) GetUserByUsername(c *fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Username cannot be empty"},
		)
	}

	foundUser, err := h.service.GetUserByUsername(username)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(
			dto.JSON{Msg: "User not found"},
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success", Data: dto.UserDetail{
			ID:        foundUser.ID,
			Username:  foundUser.Username,
			Email:     foundUser.Email,
			CreatedAt: foundUser.CreatedAt,
			UpdatedAt: foundUser.UpdatedAt,
		}},
	)
}

// @Summary Update user
// @Description Updates user details by ID
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID to be updated"
// @Param user body dto.UserData true "Updated user data"
// @Success 200 {object} dto.JSON
// @Failure 400 {object} dto.JSON
// @Failure 404 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid user ID"},
		)
	}

	var newUserData dto.UserData
	if err := c.BodyParser(&newUserData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid request body"},
		)
	}

	if err := h.validate.Struct(newUserData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: err.Error()},
		)
	}

	if err := h.service.UpdateUser(&user.User{
		ID:       uint(id),
		Username: newUserData.Username,
		Email:    newUserData.Email,
		Password: newUserData.Password,
	}); err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(
				dto.JSON{Msg: "User not found"},
			)
		}
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.JSON{Msg: "Failed to update user"},
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success"},
	)
}

// DeleteUser handles user deletion.
// @Summary Delete user
// @Description Deletes a user by ID
// @Tags Users
// @Produce json
// @Param id path int true "User ID to be deleted"
// @Success 200 {object} dto.JSON
// @Failure 400 {object} dto.JSON
// @Failure 500 {object} dto.JSON
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.JSON{Msg: "Invalid user ID"},
		)
	}

	if err := h.service.DeleteUser(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.JSON{Msg: "Failed to delete user"},
		)
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success"},
	)
}

// GetAllUsers handles retrieving all users.
// @Summary Get all users
// @Description Retrieves a list of all users
// @Tags Users
// @Produce json
// @Success 200 {object} dto.JSON{data=[]dto.UserDetail}
// @Failure 500 {object} dto.JSON
// @Router /users [get]
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	users, err := h.service.GetAllUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.JSON{Msg: "Failed to retrieve users"},
		)
	}

	data := make([]dto.UserDetail, 0, len(users))
	for _, userModel := range users {
		data = append(data, dto.UserDetail{
			ID:        userModel.ID,
			Username:  userModel.Username,
			Email:     userModel.Email,
			CreatedAt: userModel.CreatedAt,
			UpdatedAt: userModel.UpdatedAt,
		})
	}

	return c.Status(fiber.StatusOK).JSON(
		dto.JSON{Msg: "success", Data: data},
	)
}
