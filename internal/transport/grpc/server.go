package grpctransport

import (
	"context"

	"github.com/iamonah/bank/internal/db/repo"
	"github.com/iamonah/bank/internal/models"
	"github.com/iamonah/bank/internal/sdk/auth"
	"github.com/iamonah/bank/internal/sdk/jobs"
	"github.com/iamonah/bank/internal/sdk/logger"
	"github.com/iamonah/bank/internal/service"
	"github.com/iamonah/bank/pb"
	"github.com/rs/zerolog"
)

type userService interface {
	CreateUser(ctx context.Context, cu service.CreateUserInput) (models.User, error)
	Login(ctx context.Context, lg service.Logininput) (*service.AuthResult, error)
	RenewAccessToken(ctx context.Context, refreshToken string) (service.RenewAccessToken, error)
}

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	us        userService
	ur        *repo.UserRepo
	jwtMaker  auth.Authenticator
	logger    *zerolog.Logger
	taskqueue jobs.TaskDistributor
}

func NewUserHandler(us userService, ur *repo.UserRepo, jtmaker auth.Authenticator, log *zerolog.Logger, taskqueue jobs.TaskDistributor) *UserHandler {
	log = logger.ServiceLogger(log, "grpc_service")
	return &UserHandler{
		us:        us,
		ur:        ur,
		jwtMaker:  jtmaker,
		logger:    log,
		taskqueue: taskqueue,
	}
}
