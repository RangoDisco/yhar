package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/repositories"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo          *repositories.UserRepository
	roleRepo      *repositories.RoleRepository
	parameters    *ParameterService
	jwtSecret     string
	refreshSecret string
}

func NewAuthService(u *repositories.UserRepository, r *repositories.RoleRepository, parameters *ParameterService, jwtSecret, refreshSecret string) *AuthService {
	return &AuthService{repo: u, roleRepo: r, parameters: parameters, jwtSecret: jwtSecret, refreshSecret: refreshSecret}
}

func (s *AuthService) EncryptPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// ComparePassword checks if the given plain password correspond to the given hash
func (s *AuthService) ComparePassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// CreateTokens creates a JWT and its refresh with user's name as claim
func (s *AuthService) CreateTokens(id int64, username, role string) (string, string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       id,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Minute * 60).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))

	if err != nil {
		return "", "", fmt.Errorf("unable to create token: %w", err)
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       id,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 168).Unix(),
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(s.refreshSecret))

	if err != nil {
		return "", "", fmt.Errorf("unable to create refresh token: %w", err)
	}

	return tokenString, refreshTokenString, nil
}

func (s *AuthService) RefreshToken(t string) (string, error) {
	token, err := ParseToken(t, s.refreshSecret)
	if err != nil {
		return "", fmt.Errorf("unable to parse token: %w", err)
	}

	id, ok := token.Claims.(jwt.MapClaims)["id"]
	if !ok {
		return "", fmt.Errorf("token missing id claim")
	}

	floatID, ok := id.(float64)
	if !ok {
		return "", fmt.Errorf("token id claim is not a valid value")
	}

	newToken, _, err := s.CreateTokens(int64(floatID), token.Claims.(jwt.MapClaims)["username"].(string), token.Claims.(jwt.MapClaims)["role"].(string))
	if err != nil {
		return "", fmt.Errorf("unable to generate new token from refresh: %w", err)
	}

	return newToken, nil
}

// HandleUserLogin receives an auth.LoginRequest
// tries to find user by its username
// compares the passwords and creates a token
func (s *AuthService) HandleUserLogin(ctx context.Context, request request.LoginRequest) (string, string, error) {

	user, err := s.repo.FindOneBy(ctx, []repositories.QueryFilter{
		{Key: "username", Value: request.Username},
	}, "Role")
	if err != nil {
		return "", "", err
	}

	success := s.ComparePassword(request.Password, user.Password)
	if !success {
		return "", "", errors.New("invalid password")
	}

	token, refresh, err := s.CreateTokens(user.ID, user.Username, string(user.Role.Name))
	if err != nil {
		return "", "", err
	}

	return token, refresh, nil
}

// ParseToken parses the given tokenString with
func ParseToken(tokenString string, secret string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("unable to parse token: %w", err)
	}

	return token, nil
}

// GetUserFromToken uses the username in the claims to find a user by its username
func (s *AuthService) GetUserFromToken(ctx context.Context, token *jwt.Token) (*models.User, error) {
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("token is invalid or expired")
	}

	rawUsername, ok := claims["username"]
	if !ok {
		return nil, errors.New("token missing username claim")
	}
	username, ok := rawUsername.(string)
	if !ok || username == "" {
		return nil, errors.New("username claim is not a valid string")
	}

	user, err := s.repo.FindOneBy(ctx, []repositories.QueryFilter{
		{Key: "username", Value: username},
	}, "Role.Permissions")

	if err != nil {
		return nil, fmt.Errorf("unable to get user from token: %w", err)
	}

	return user, nil
}

func (s *AuthService) RegisterUser(ctx context.Context, body request.RegisterRequest) (*models.User, error) {
	user, err := s.buildUser(ctx, body)
	if err != nil {
		return nil, err
	}

	err = s.repo.Persist(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) RegisterFirstUser(ctx context.Context, body request.RegisterRequest) (*models.User, error) {
	body.Role = models.RoleAdmin

	isSetup, err := s.parameters.IsSetup(ctx)
	if err != nil {
		return nil, err
	}
	if isSetup == true {
		return nil, errors.New("setup is already completed, cannot register first user")
	}

	user, err := s.buildUser(ctx, body)
	if err != nil {
		return nil, err
	}

	err = s.repo.PersistFirstUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) buildUser(ctx context.Context, body request.RegisterRequest) (*models.User, error) {
	role, err := s.roleRepo.FindOneBy(ctx, []repositories.QueryFilter{
		{Key: "name", Value: body.Role},
	})
	if err != nil {
		return nil, fmt.Errorf("unable to find role: %w", err)
	}

	hashedPassword, err := s.EncryptPassword(body.Password)
	if err != nil {
		return nil, err
	}

	return &models.User{
		Username:   body.Username,
		Password:   hashedPassword,
		Origin:     models.UserLocal,
		RoleID:     role.ID,
		ExternalID: body.ExternalID,
		IsPublic:   body.IsPublic,
	}, nil
}
