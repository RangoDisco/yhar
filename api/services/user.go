package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/rangodisco/yhar/api/dto/response"
	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/repositories"
	"gorm.io/gorm"
)

type UserService struct {
	repo     *repositories.UserRepository
	roleRepo *repositories.RoleRepository
}

func NewUserService(repo *repositories.UserRepository, roleRepo *repositories.RoleRepository) *UserService {
	return &UserService{repo: repo, roleRepo: roleRepo}
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*response.User, error) {
	user, err := s.repo.FindOneByID(ctx, id, "Role.Permissions")
	if err != nil {
		return nil, fmt.Errorf("unable to find user by ID: %w", err)
	}

	return response.NewUser(user), nil
}

func (s *UserService) GetOrCreateUser(ctx context.Context, username string) (*models.User, error) {
	if username == "" {
		return nil, fmt.Errorf("username is required")
	}

	filter := []repositories.QueryFilter{{Key: "username", Value: username}}
	user, err := s.repo.FindOneBy(ctx, filter, "Role.Permissions")
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("unable to find user: %w", err)
	}

	role, err := s.roleRepo.FindOneBy(ctx, []repositories.QueryFilter{{Key: "name", Value: models.RoleUser}})
	if err != nil {
		return nil, fmt.Errorf("unable to find default role: %w", err)
	}

	model := &models.User{
		Username: username,
		Origin:   models.UserSubsonic,
		RoleID:   role.ID,
	}
	err = s.repo.Persist(ctx, model)
	if err != nil {
		// Possible race condition where the user was inserted by another routine
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return s.repo.FindOneBy(ctx, filter, "Role.Permissions")
		}
		return nil, err
	}

	return model, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (*models.User, error) {
	return s.repo.FindOneByID(ctx, id, "Role.Permissions")
}
