package services

import (
	"context"
	"strconv"

	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/repositories"
)

type ParameterService struct {
	repo *repositories.ParameterRepository
}

func NewParameterService(repo *repositories.ParameterRepository) *ParameterService {
	return &ParameterService{
		repo: repo,
	}
}

func (s *ParameterService) IsSetup(ctx context.Context) (bool, error) {
	param, err := s.repo.FindOneBy(ctx, []repositories.QueryFilter{{Key: "key", Value: models.ParameterSetupCompleted}})
	if err != nil {
		return false, err
	}

	if param == nil || param.Value == "" {
		return false, nil
	}

	// Parse value into bool
	boolValue, err := strconv.ParseBool(param.Value)
	if err != nil {
		return false, err
	}

	return boolValue, nil
}
