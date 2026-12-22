package sproduct

import (
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid"

	"github.com/Staysy-V/catalog-service/internal/app/entity"
	"github.com/Staysy-V/catalog-service/internal/app/repository"
	"github.com/Staysy-V/catalog-service/internal/app/service"
)

type srv struct {
	repoCategory repository.Category
	repoProduct  repository.Product
}

func NewService(repoCategory repository.Category, repoProduct repository.Product) service.Product {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestProductCreate) (entity.Product, error) {
	sameName, err := s.repoProduct.List(ctx, &req.Name, nil)
	if err != nil {
		return entity.Product{}, err
	}
	if len(sameName) > 0 {
		return entity.Product{}, entity.ErrAlreadyExists
	}

	catExists, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
	if err != nil {
		return entity.Product{}, fmt.Errorf("get category: %w", err)
	}
	if len(catExists) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}

	now := time.Now()
	prod := entity.Product{
		GUID:         uuid.Must(uuid.NewV4()),
		Name:         req.Name,
		Description:  req.Description, // *string → *string
		Price:        req.Price,
		CategoryGUID: req.CategoryGUID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repoProduct.Create(ctx, prod); err != nil {
		return entity.Product{}, fmt.Errorf("create product: %w", err)
	}
	return prod, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	return s.repoProduct.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestProductUpdate) (entity.Product, error) {
	crnProd, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return entity.Product{}, err
	}
	if len(crnProd) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}

	prod := crnProd[0]

	if req.Name != "" {
		sameName, err := s.repoProduct.List(ctx, &req.Name, nil)
		if err != nil {
			return entity.Product{}, fmt.Errorf("list products by name: %w", err)
		}
		for _, p := range sameName {
			if p.GUID != guid {
				return entity.Product{}, entity.ErrAlreadyExists
			}
		}
		prod.Name = req.Name
	}

	if req.CategoryGUID != uuid.Nil {
		cats, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
		if err != nil {
			return entity.Product{}, fmt.Errorf("get category: %w", err)
		}
		if len(cats) == 0 {
			return entity.Product{}, entity.ErrNotFound
		}
		prod.CategoryGUID = req.CategoryGUID
	}

	if req.Description != nil {
		prod.Description = req.Description
	}

	if req.Price > 0 {
		prod.Price = req.Price
	}

	prod.UpdatedAt = time.Now()

	if err := s.repoProduct.Update(ctx, prod); err != nil {
		return entity.Product{}, fmt.Errorf("update product: %w", err)
	}
	return prod, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	founding, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return fmt.Errorf("get product: %w", err)
	}
	if len(founding) == 0 {
		return entity.ErrNotFound
	}
	if err := s.repoProduct.Delete(ctx, guid); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

func (s *srv) List(ctx context.Context, req entity.RequestProductList) ([]entity.Product, error) {
	return s.repoProduct.List(ctx, nil, req.CategoryGUID)
}
