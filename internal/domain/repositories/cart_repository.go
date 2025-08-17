package repositories

import "api-kelontong/internal/domain/entities"

type CartRepository interface {
	GetByUserID(userID uint) (*entities.Cart, error)
	Create(cart *entities.Cart) error
	Update(cart *entities.Cart) error
	AddItem(cartItem *entities.CartItem) error
	UpdateItem(cartItem *entities.CartItem) error
	RemoveItem(cartID, productID uint) error
	ClearCart(cartID uint) error
}