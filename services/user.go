package services

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Mubarik-Siraji/capstone-project/constants"
	"github.com/Mubarik-Siraji/capstone-project/helpers"
	"golang.org/x/crypto/bcrypt"

	"github.com/Mubarik-Siraji/capstone-project/dtos"
	"github.com/Mubarik-Siraji/capstone-project/models"
	"github.com/Mubarik-Siraji/capstone-project/repository"
)

type UserService struct {
	repo *repository.UserRepo
}

func RegisterUserService(repo *repository.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (svc *UserService) CreateUser(data *dtos.CreateUserDto) (int, error) {
	email := strings.ToLower(data.EmailAddress)

	_, err := svc.repo.GetUserByEmail(email)
	if err == nil {
		return http.StatusConflict, errors.New("user with this email already exists")
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return http.StatusInternalServerError, errors.New(constants.DefualtErrorMsg)
	}

	data.Password = string(hashBytes)

	err = svc.repo.CreateUser(models.User{
		FullName:     data.FullName,
		EmailAddress: email,
		Password:     data.Password,
	})
	if err != nil {
		return http.StatusInternalServerError, errors.New(constants.FailedToCreateUser)
	}

	return http.StatusCreated, nil
}

func (svc *UserService) LoginUser(
	data dtos.LoginUserRequest,
) (*dtos.LoginUserResponse, int, error) {

	email := strings.ToLower(data.EmailAddress)

	user, err := svc.repo.GetUserByEmail(email)
	if err != nil {
		return nil, http.StatusUnauthorized, errors.New(constants.InvalidCredentials)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.Password)); err != nil {
		return nil, http.StatusUnauthorized, errors.New(constants.InvalidCredentials)
	}

	accessToken, err := helpers.GenerateJWT(
		user.Role,
		user.EmailAddress,
		time.Now().Add(15*time.Minute).Unix(),
		false,
	)
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefualtErrorMsg)
	}

	refreshToken, err := helpers.GenerateJWT(
		user.Role,
		user.EmailAddress,
		time.Now().Add(72*time.Hour).Unix(),
		true,
	)
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefualtErrorMsg)
	}

	response := &dtos.LoginUserResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}

	return response, http.StatusOK, nil
}

func (svc *UserService) WhoAmI(email string) (*models.User, error) {
	user, err := svc.repo.GetUserByEmail(email)
	if err != nil {
		slog.Error("failed to retrieve user details", "error", err.Error())
		return nil, errors.New(constants.NotFoundUser)
	}
	return &user, nil
}

func (svc *UserService) RefreshAccessToken(email string) (*dtos.LoginUserResponse, int, error) {

	user, err := svc.repo.GetUserByEmail(email)
	if err != nil {
			slog.Error("failed to retrieve user details during token refresh", "error", err.Error())
		return nil, http.StatusUnauthorized, errors.New(constants.DefualtErrorMsg)
	}

	accessToken, err := helpers.GenerateJWT(
		user.Role,
		user.EmailAddress,
		time.Now().Add(15*time.Minute).Unix(),
		false,
	)
	if err != nil {
		slog.Error("failed to generate access token")
		return nil, http.StatusInternalServerError, errors.New(constants.DefualtErrorMsg)
	}

	refreshToken, err := helpers.GenerateJWT(
		user.Role,
		user.EmailAddress,
		time.Now().Add(72*time.Hour).Unix(),
		true,
	)
	if err != nil {
		slog.Error("failed to generate refresh token")
		return nil, http.StatusInternalServerError, errors.New(constants.DefualtErrorMsg)
	}

	err = svc.repo.UpdateLastLogin(int(user.ID))
	if err != nil {
		slog.Error("failed to update last login time", "error", err.Error())
		return nil, http.StatusUnauthorized, errors.New(constants.DefualtErrorMsg)
	}

	return &dtos.LoginUserResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, http.StatusOK, nil
}


