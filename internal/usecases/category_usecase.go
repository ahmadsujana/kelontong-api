package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
)

type CategoryUsecase struct {
	categoryRepo repositories.CategoryRepository
}

func NewCategoryUsecase(categoryRepo repositories.CategoryRepository) *CategoryUsecase {
	return &CategoryUsecase{
		categoryRepo: categoryRepo,
	}
}

func (uc *CategoryUsecase) CreateCategory(req *entities.CreateCategoryRequest) (*entities.Category, error) {
	if _, err := uc.categoryRepo.GetByName(req.Name); err == nil {
		return nil, errors.New("category name already exists")
	}

	category := &entities.Category{
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
	}

	if err := uc.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (uc *CategoryUsecase) GetAllCategories() ([]entities.Category, error) {
	return uc.categoryRepo.GetAll()
}

func (uc *CategoryUsecase) GetCategoryByID(id uint) (*entities.Category, error) {
	return uc.categoryRepo.GetByID(id)
}

func (uc *CategoryUsecase) UpdateCategory(id uint, updates map[string]interface{}) (*entities.Category, error) {
	category, err := uc.categoryRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("category not found")
	}

	if name, ok := updates["name"].(string); ok {
		category.Name = name
	}
	if description, ok := updates["description"].(string); ok {
		category.Description = description
	}
	if isActive, ok := updates["is_active"].(bool); ok {
		category.IsActive = isActive
	}

	if err := uc.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (uc *CategoryUsecase) DeleteCategory(id uint) error {
	if _, err := uc.categoryRepo.GetByID(id); err != nil {
		return errors.New("category not found")
	}
	return uc.categoryRepo.Delete(id)
}