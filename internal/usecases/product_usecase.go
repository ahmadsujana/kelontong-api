package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
	"strconv"
)

type ProductUsecase struct {
	productRepo repositories.ProductRepository
}

func NewProductUsecase(productRepo repositories.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		productRepo: productRepo,
	}
}

func (uc *ProductUsecase) CreateProduct(product *entities.Product) error {
	if product.Name == "" {
		return errors.New("Nama produk wajib diisi")
	}
	if product.Barcode == "" {
		return errors.New("Barcode wajib diisi")
	}
	
	// Check barcode uniqueness
	if _, err := uc.productRepo.GetByBarcode(product.Barcode); err == nil {
		return errors.New("Barcode sudah digunakan oleh produk lain")
	}
	
	if product.Price <= 0 {
		return errors.New("Harga jual harus lebih dari 0")
	}
	if product.Cost <= 0 {
		return errors.New("Harga beli harus lebih dari 0")
	}
	if product.Price < product.Cost {
		return errors.New("Harga jual tidak boleh kurang dari harga beli")
	}
	if product.Stock < 0 {
		return errors.New("Stok tidak boleh negatif")
	}
	if product.CategoryID == nil {
		return errors.New("Kategori wajib dipilih")
	}
	return uc.productRepo.Create(product)
}

func (uc *ProductUsecase) GetProductByBarcode(barcode string) (*entities.Product, error) {
	if barcode == "" {
		return nil, errors.New("barcode is required")
	}
	return uc.productRepo.GetByBarcode(barcode)
}

func (uc *ProductUsecase) GetAllProducts() ([]entities.Product, error) {
	return uc.productRepo.GetAll()
}

func (uc *ProductUsecase) GetAllProductsWithFilter(filter entities.ProductFilter) (*entities.ProductListResponse, error) {
	return uc.productRepo.GetAllWithFilter(filter)
}

func (uc *ProductUsecase) UpdateProduct(product *entities.Product) error {
	return uc.productRepo.Update(product)
}

func (uc *ProductUsecase) GetStockReport() ([]entities.StockReport, error) {
	products, err := uc.productRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var reports []entities.StockReport
	for _, product := range products {
		status := "OK"
		if product.Stock <= 1 {
			status = "LOW"
		}
		
		reports = append(reports, entities.StockReport{
			ProductID:   product.ID,
			ProductName: product.Name,
			Barcode:     product.Barcode,
			Stock:       product.Stock,
			Status:      status,
		})
	}
	
	return reports, nil
}

func (uc *ProductUsecase) AdjustStock(productID uint, newQuantity int, notes string) error {
	product, err := uc.productRepo.GetByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	product.Stock = newQuantity
	return uc.productRepo.Update(product)
}

func (uc *ProductUsecase) GetProductCategories() ([]string, error) {
	return uc.productRepo.GetUniqueCategories()
}

func (uc *ProductUsecase) UpdateProductByID(id string, product *entities.Product) error {
	parsedID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return errors.New("ID produk tidak valid")
	}
	
	if product.Name == "" {
		return errors.New("Nama produk wajib diisi")
	}
	if product.Barcode == "" {
		return errors.New("Barcode wajib diisi")
	}
	if product.Price <= 0 {
		return errors.New("Harga jual harus lebih dari 0")
	}
	if product.Cost <= 0 {
		return errors.New("Harga beli harus lebih dari 0")
	}
	if product.Price < product.Cost {
		return errors.New("Harga jual tidak boleh kurang dari harga beli")
	}
	if product.Stock < 0 {
		return errors.New("Stok tidak boleh negatif")
	}
	if product.CategoryID == nil {
		return errors.New("Kategori wajib dipilih")
	}
	
	// Check barcode uniqueness (exclude current product)
	existing, err := uc.productRepo.GetByBarcode(product.Barcode)
	if err == nil && existing.ID != uint(parsedID) {
		return errors.New("Barcode sudah digunakan oleh produk lain")
	}
	
	product.ID = uint(parsedID)
	return uc.productRepo.Update(product)
}

func (uc *ProductUsecase) DeleteProductByID(id string) error {
	parsedID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return errors.New("ID produk tidak valid")
	}
	return uc.productRepo.Delete(uint(parsedID))
}

func (uc *ProductUsecase) AddStockByBarcode(barcode string, quantity int) (*entities.Product, error) {
	product, err := uc.productRepo.GetByBarcode(barcode)
	if err != nil {
		return nil, errors.New("Produk dengan barcode tersebut belum tersedia")
	}

	product.Stock += quantity
	err = uc.productRepo.Update(product)
	if err != nil {
		return nil, errors.New("Gagal menambah stok produk")
	}

	return product, nil
}