package service

import (
	"errors"
	"produk-management/entity"
	"produk-management/repo"
)

type ProductService interface {
	GetAll() []entity.Product
	GetByID(id int) (*entity.Product, error)
	AddProduct(product entity.Product) (entity.Product, error)
	UpdateProduct(product entity.Product) (entity.Product, error)
	DeleteProduct(id int) error
}

type ProductServ struct {
	repo *repo.ProductRepo
}

func NewProductService(r *repo.ProductRepo) ProductService {
	return &ProductServ{
		repo: r,
	}
}

func (p *ProductServ) GetAll() []entity.Product {
	return p.repo.GetAllProduct()
}

func (p *ProductServ) GetByID(id int) (*entity.Product, error) {
	return p.repo.GetProductByID(id)
}

func (p *ProductServ) AddProduct(product entity.Product) (entity.Product, error) {
	if product.Name == "" {
		return entity.Product{}, errors.New("Product name cannot be empty")
	}
	if product.Price <= 0 {
		return entity.Product{}, errors.New("Product price must be greater than zero")
	}
	if product.Stock <= 0 {
		return entity.Product{}, errors.New("Product stock must be greater than zero")
	}

	return p.repo.AddProduct(product)
}

func (p *ProductServ) UpdateProduct(product entity.Product) (entity.Product, error) {
	data, err := p.repo.GetProductByID(product.ID)
	if err != nil {
		return entity.Product{}, err
	}

	if product.Name == "" {
		return entity.Product{}, errors.New("Product name cannot be empty")
	}
	if product.Price <= 0 {
		return entity.Product{}, errors.New("Product price must be greater than zero")
	}
	if product.Stock <= 0 {
		return entity.Product{}, errors.New("Product stock must be greater than zero")
	}

	product.ID = data.ID
	return p.repo.UpdateProduct(product)
}

func (p *ProductServ) DeleteProduct(id int) error {
	_, err := p.repo.GetProductByID(id)
	if err != nil {
		return errors.New("Product Not Found!")
	}

	return p.repo.DeleteProduct(id)
}
