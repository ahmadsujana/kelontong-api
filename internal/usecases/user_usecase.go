package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	userRepo repositories.UserRepository
}

func NewUserUsecase(userRepo repositories.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

func (uc *UserUsecase) CreateUser(req *entities.CreateUserRequest) (*entities.User, error) {
	// Check if username exists
	if _, err := uc.userRepo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("username already exists")
	}

	// Check if email exists
	if _, err := uc.userRepo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entities.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     req.Role,
		IsActive: true,
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUsecase) GetAllUsers() ([]entities.User, error) {
	return uc.userRepo.GetAll()
}

func (uc *UserUsecase) GetAllUsersWithFilter(page, limit, search string) ([]entities.User, int64, error) {
	return uc.userRepo.GetAllWithFilter(page, limit, search)
}

func (uc *UserUsecase) GetUserByID(id uint) (*entities.User, error) {
	return uc.userRepo.GetByID(id)
}

func (uc *UserUsecase) UpdateUser(id uint, updates map[string]interface{}) (*entities.User, error) {
	user, err := uc.userRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Update fields
	if username, ok := updates["username"].(string); ok {
		user.Username = username
	}
	if email, ok := updates["email"].(string); ok {
		user.Email = email
	}
	if role, ok := updates["role"].(entities.Role); ok {
		user.Role = role
	}
	if isActive, ok := updates["is_active"].(bool); ok {
		user.IsActive = isActive
	}

	if err := uc.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUsecase) DeleteUser(id uint) error {
	if _, err := uc.userRepo.GetByID(id); err != nil {
		return errors.New("user not found")
	}
	return uc.userRepo.Delete(id)
}

func (uc *UserUsecase) HasPermission(userRole entities.Role, requiredRole entities.Role) bool {
	roleHierarchy := map[entities.Role]int{
		entities.RoleCashier: 1,
		entities.RoleManager: 2,
		entities.RoleAdmin:   3,
	}

	return roleHierarchy[userRole] >= roleHierarchy[requiredRole]
}