package scategory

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

func NewService(repoCategory repository.Category, repoProduct repository.Product) service.Category {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestCategoryCreate) (entity.Category, error) {
	existing, err := s.repoCategory.List(ctx, &req.Name)
	if err != nil {
		return entity.Category{}, err
	}
	if len(existing) > 0 {
		return entity.Category{}, entity.ErrAlreadyExists
	}

	now := time.Now()
	category := entity.Category{
		GUID:      uuid.Must(uuid.NewV4()),
		Name:      req.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repoCategory.Create(ctx, category); err != nil {
		return entity.Category{}, err
	}

	return category, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Category, error) {
	return s.repoCategory.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestCategoryUpdate) (entity.Category, error) {
	crnCategory, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return entity.Category{}, err
	}
	if len(crnCategory) == 0 {
		return entity.Category{}, entity.ErrNotFound
	}

	category := crnCategory[0]

	if req.Name != "" {
		sameName, err := s.repoCategory.List(ctx, &req.Name)
		if err != nil {
			return entity.Category{}, err
		}
		for _, c := range sameName {
			if c.GUID != guid {
				return entity.Category{}, entity.ErrAlreadyExists
			}
		}
		category.Name = req.Name
	}
	category.UpdatedAt = time.Now()

	if err := s.repoCategory.Update(ctx, category); err != nil {
		return entity.Category{}, err
	}
	return category, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	catExists, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return fmt.Errorf("get category: %w", err)
	}
	if len(catExists) == 0 {
		return entity.ErrNotFound
	}

	products, err := s.repoProduct.List(ctx, nil, &guid, nil, nil)
	if err != nil {
		return fmt.Errorf("list products by category: %w", err)
	}
	if len(products) > 0 {
		return entity.ErrCategoryHasProducts
	}

	if err := s.repoCategory.Delete(ctx, guid); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	return nil
}

func (s *srv) List(ctx context.Context) ([]entity.Category, error) {
	return s.repoCategory.List(ctx, nil)
}
