package repo

import (
	"errors"
	"produk-management/entity"
)

type ProductRepo struct {
	prd []entity.Product
	index map[int]int
	LastID int
}

func NewProductRepo() *ProductRepo {
	return &ProductRepo{
		prd : []entity.Product{},
		index : make(map[int]int),
		LastID : 0,
	}
}

func (p *ProductRepo) AddProduct(product entity.Product) (entity.Product, error) {
	if product.Name == "" || product.Price <= 0 || product.Stock < 0 {
		return entity.Product{},errors.New("Invalid Input!") 
	}
	p.LastID++
	product.ID = p.LastID

	p.prd = append(p.prd, product)
	p.index[product.ID] = len(p.prd) -1

	return product, nil
}

func (p *ProductRepo) GetAllProduct() []entity.Product{
	return p.prd
}

func (p *ProductRepo) GetProductByID(id int) (*entity.Product, error){
	idx, ok := p.index[id]
	if !ok {
		return nil, errors.New("Product Not Found!")
	}

	return &p.prd[idx], nil
} 

func (p *ProductRepo) UpdateProduct(product entity.Product) (entity.Product, error){
	idx, ok := p.index[product.ID]
	if !ok {
		return entity.Product{}, errors.New("Product Not Found!")
	}

	p.prd[idx].Name = product.Name
	p.prd[idx].Price = product.Price
	p.prd[idx].Stock = product.Stock

	return p.prd[idx], nil
}

func (p *ProductRepo) DeleteProduct(id int) error{
	idx, ok := p.index[id]
	if !ok {
		return errors.New("Product Not Found!")
	}

	lastIdx := len(p.prd) -1

	if idx != lastIdx{
		lastprd := p.prd[lastIdx]
		p.prd[idx] = lastprd
		p.index[lastprd.ID] = idx
	}

	p.prd = p.prd[:lastIdx]
	delete(p.index, id)
	return nil
}