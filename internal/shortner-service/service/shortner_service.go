package service

import (
	"errors"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/model"
	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/repository"
	"github.com/dev-mayanktiwari/url-shortner/pkg/utils"
)

const codeLength = 8

type ShortnerService struct {
	repo *repository.URLMappingRepository
}

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func NewShortenerService(repo *repository.URLMappingRepository) *ShortnerService {
	return &ShortnerService{repo: repo}
}

func (s *ShortnerService) GenerateShortCode(url string, ownerID int64) (string, error) {
	const maxAttempts = 5
	var code string
	var err error

	for i := 0; i < maxAttempts; i++ {
		code, err = utils.GenerateShortCode(codeLength)

		if err != nil {
			return "", err
		}

		existing, _ := s.repo.GetByShortCode(code)

		if existing == nil {

			mapping := &model.URLMapping{
				ShortCode:   code,
				OriginalURL: url,
				OwnerID:     ownerID,
			}

			err := s.repo.Create(mapping)

			return code, err
		}
	}
	return "", errors.New("could not generate unique code, try again")
}

func (s *ShortnerService) ListUserLinks(ownerID int64) ([]model.URLMapping, error) {
	return s.repo.ListByOwner(ownerID)
}
