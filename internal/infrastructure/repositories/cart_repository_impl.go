package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"gorm.io/gorm"
)

type cartRepositoryImpl struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) repositories.CartRepository {
	return &cartRepositoryImpl{db: db}
}

func (r *cartRepositoryImpl) GetByUserID(userID uint) (*entities.Cart, error) {
	var cart entities.Cart
	err := r.db.Preload("Items.Product").Where("user_id = ?", userID).First(&cart).Error
	if err == gorm.ErrRecordNotFound {
		// Create new cart if not exists
		cart = entities.Cart{UserID: userID}
		err = r.db.Create(&cart).Error
		if err != nil {
			return nil, err
		}
	}
	return &cart, err
}

func (r *cartRepositoryImpl) Create(cart *entities.Cart) error {
	return r.db.Create(cart).Error
}

func (r *cartRepositoryImpl) Update(cart *entities.Cart) error {
	return r.db.Save(cart).Error
}

func (r *cartRepositoryImpl) AddItem(cartItem *entities.CartItem) error {
	return r.db.Create(cartItem).Error
}

func (r *cartRepositoryImpl) UpdateItem(cartItem *entities.CartItem) error {
	return r.db.Save(cartItem).Error
}

func (r *cartRepositoryImpl) RemoveItem(cartID, productID uint) error {
	return r.db.Where("cart_id = ? AND product_id = ?", cartID, productID).Delete(&entities.CartItem{}).Error
}

func (r *cartRepositoryImpl) ClearCart(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&entities.CartItem{}).Error
}