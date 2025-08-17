package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
)

type CartUsecase struct {
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductRepository
}

func NewCartUsecase(cartRepo repositories.CartRepository, productRepo repositories.ProductRepository) *CartUsecase {
	return &CartUsecase{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (uc *CartUsecase) AddToCart(userID uint, req *entities.AddToCartRequest) error {
	// Get product by barcode
	product, err := uc.productRepo.GetByBarcode(req.Barcode)
	if err != nil {
		return errors.New("product not found")
	}

	// Check stock availability
	if product.Stock < req.Quantity {
		return errors.New("insufficient stock")
	}

	// Get or create cart
	cart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		return err
	}

	// Check if item already exists in cart
	var existingItem *entities.CartItem
	for i := range cart.Items {
		if cart.Items[i].ProductID == product.ID {
			existingItem = &cart.Items[i]
			break
		}
	}

	if existingItem != nil {
		// Update existing item
		existingItem.Quantity += req.Quantity
		return uc.cartRepo.UpdateItem(existingItem)
	} else {
		// Add new item
		cartItem := &entities.CartItem{
			CartID:    cart.ID,
			ProductID: product.ID,
			Quantity:  req.Quantity,
		}
		return uc.cartRepo.AddItem(cartItem)
	}
}

func (uc *CartUsecase) GetCart(userID uint) (*entities.Cart, error) {
	return uc.cartRepo.GetByUserID(userID)
}

func (uc *CartUsecase) RemoveFromCart(userID, productID uint) error {
	cart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		return err
	}
	return uc.cartRepo.RemoveItem(cart.ID, productID)
}

func (uc *CartUsecase) ClearCart(userID uint) error {
	cart, err := uc.cartRepo.GetByUserID(userID)
	if err != nil {
		return err
	}
	return uc.cartRepo.ClearCart(cart.ID)
}