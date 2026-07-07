package authgrpc

import (
	"context"

	authv1 "github.com/acyushka/messenger/libraries/api/auth/v1"
	"github.com/acyushka/messenger/services/auth/internal/domain/models"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ServerAPI struct {
	authv1.UnimplementedAuthServiceServer
	auth AuthService
	user UserService
}

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (*models.Tokens, error)
	Login(ctx context.Context, email, password string) (*models.User, *models.Tokens, error)
	RefreshTokens(ctx context.Context, refreshToken string) (*models.Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
}

type UserService interface {
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
	GetUsersByIDs(ctx context.Context, userIDs []string) ([]*models.User, error)
	UpdateUser(ctx context.Context, user *UpdateUserInput) (*models.User, error)
	DeleteUser(ctx context.Context, userID string) error
}

func Register(gRPCServer *grpc.Server, authService AuthService) {
	authv1.RegisterAuthServiceServer(gRPCServer, &ServerAPI{auth: authService})
}

func (s *ServerAPI) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "full name is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	tokens, err := s.auth.Register(ctx, req.GetName(), req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to register user")
	}

	return &authv1.RegisterResponse{
		Tokens: &authv1.Tokens{
			AccessToken:      tokens.AccessToken,
			RefreshToken:     tokens.RefreshToken,
			AccessExpiresAt:  timestamppb.New(tokens.AccessExpiresAt),
			RefreshExpiresAt: timestamppb.New(tokens.RefreshExpiresAt),
		},
	}, nil
}

func (s *ServerAPI) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	user, tokens, err := s.auth.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to login user")
	}

	return &authv1.LoginResponse{
		User: &authv1.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
		Tokens: &authv1.Tokens{
			AccessToken:      tokens.AccessToken,
			RefreshToken:     tokens.RefreshToken,
			AccessExpiresAt:  timestamppb.New(tokens.AccessExpiresAt),
			RefreshExpiresAt: timestamppb.New(tokens.RefreshExpiresAt),
		},
	}, nil
}

func (s *ServerAPI) Refresh(ctx context.Context, req *authv1.RefreshRequest) (*authv1.RefreshResponse, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	tokens, err := s.auth.RefreshTokens(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to refresh tokens")
	}

	return &authv1.RefreshResponse{
		Tokens: &authv1.Tokens{
			AccessToken:      tokens.AccessToken,
			RefreshToken:     tokens.RefreshToken,
			AccessExpiresAt:  timestamppb.New(tokens.AccessExpiresAt),
			RefreshExpiresAt: timestamppb.New(tokens.RefreshExpiresAt),
		},
	}, nil
}

func (s *ServerAPI) Logout(ctx context.Context, req *authv1.LogoutRequest) (*emptypb.Empty, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	if err := s.auth.Logout(ctx, req.GetRefreshToken()); err != nil {
		return nil, status.Error(codes.Internal, "failed to logout user")
	}

	return &emptypb.Empty{}, nil
}

func (s *ServerAPI) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.GetUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}

	user, err := s.user.GetUserByID(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	return &authv1.GetUserResponse{
		User: &authv1.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
	}, nil
}

func (s *ServerAPI) GetUsersByIds(ctx context.Context, req *authv1.GetUsersByIdsRequest) (*authv1.GetUsersByIdsResponse, error) {
	if len(req.GetUserIds()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "user ids are required")
	}

	users, err := s.user.GetUsersByIDs(ctx, req.GetUserIds())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get users")
	}

	return &authv1.GetUsersByIdsResponse{
		Users: convertUsersToProto(users),
	}, nil
}

func (s *ServerAPI) UpdateUser(ctx context.Context, req *authv1.UpdateUserRequest) (*authv1.UpdateUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}
	if req.Name == nil && *req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name can not be empty")
	}
	if req.Email == nil && *req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email can not be empty")
	}

	user, err := s.user.UpdateUser(ctx, &UpdateUserInput{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	return &authv1.UpdateUserResponse{
		User: &authv1.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
	}, nil
}

func (s *ServerAPI) DeleteUser(ctx context.Context, req *authv1.DeleteUserRequest) (*emptypb.Empty, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is required")
	}

	if err := s.user.DeleteUser(ctx, req.GetUserId()); err != nil {
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	return &emptypb.Empty{}, nil
}

func convertUsersToProto(users []*models.User) []*authv1.User {
	protoUsers := make([]*authv1.User, len(users))
	for i, user := range users {
		protoUsers[i] = &authv1.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		}
	}
	return protoUsers
}
