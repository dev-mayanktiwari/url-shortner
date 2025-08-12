package repository

import (
	"errors"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/model"
	"gorm.io/gorm"
)

type URLMappingRepository struct {
	db *gorm.DB
}

func NewURLMappingRepository(db *gorm.DB) *URLMappingRepository {
	return &URLMappingRepository{db}
}

func (r *URLMappingRepository) Create(mapping *model.URLMapping) error {
	return r.db.Create(mapping).Error
}

func (r *URLMappingRepository) ListByOwner(ownerID int64) ([]model.URLMapping, error) {
	var mappings []model.URLMapping
	err := r.db.Where("owner_id = ?", ownerID).Find(&mappings).Error
	return mappings, err
}

func (r *URLMappingRepository) GetByShortCode(code string) (*model.URLMapping, error) {
	var mapping model.URLMapping
	err := r.db.Where("short_code = ?", code).First(&mapping).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Not found is not an error for this use case
		}
		return nil, err
	}
	return &mapping, nil
}

func (r *URLMappingRepository) Update(mapping *model.URLMapping) error {
	return r.db.Save(mapping).Error
}
