package auth

import (
	"context"
	"time"

	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/internal/infrastructure/redis"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	"github.com/zhak0nty/gocloud/pkg/config"
	pkgjwt "github.com/zhak0nty/gocloud/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthResult struct {
	User         *domain.User
	AccessToken  string
	RefreshToken string
	AccessExp    time.Time
}

type UseCase struct {
	users      domain.UserRepository
	tokens     *redis.TokenStore
	audit      domain.AuditRepository
	jwtMgr     *pkgjwt.Manager
	jwtCfg     config.JWTConfig
	storageCfg config.StorageConfig
}

func New(
	users domain.UserRepository,
	tokens *redis.TokenStore,
	audit domain.AuditRepository,
	jwtMgr *pkgjwt.Manager,
	jwtCfg config.JWTConfig,
	storageCfg config.StorageConfig,
) *UseCase {
	return &UseCase{users: users, tokens: tokens, audit: audit, jwtMgr: jwtMgr, jwtCfg: jwtCfg, storageCfg: storageCfg}
}

func (uc *UseCase) Register(ctx context.Context, in RegisterInput, ip, ua string) (*AuthResult, error) {
	if _, err := uc.users.FindByEmail(ctx, in.Email); err == nil {
		return nil, apierr.ErrConflict
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apierr.ErrInternal
	}

	user := &domain.User{
		Email:             in.Email,
		PasswordHash:      string(hash),
		DisplayName:       in.DisplayName,
		Role:              domain.RoleUser,
		StorageQuotaBytes: uc.storageCfg.QuotaDefaultBytes,
	}
	if err := uc.users.Create(ctx, user); err != nil {
		return nil, err
	}

	result, err := uc.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: user.ID, Action: domain.ActionRegister, IP: ip, UserAgent: ua,
		Timestamp: time.Now(),
	})
	return result, nil
}

func (uc *UseCase) Login(ctx context.Context, in LoginInput, ip, ua string) (*AuthResult, error) {
	user, err := uc.users.FindByEmail(ctx, in.Email)
	if err != nil {
		return nil, apierr.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return nil, apierr.ErrUnauthorized
	}

	result, err := uc.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: user.ID, Action: domain.ActionLogin, IP: ip, UserAgent: ua,
		Timestamp: time.Now(),
	})
	return result, nil
}

func (uc *UseCase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	claims, err := uc.jwtMgr.ParseRefresh(refreshToken)
	if err != nil {
		return nil, apierr.ErrTokenInvalid
	}

	valid, err := uc.tokens.IsRefreshTokenValid(ctx, claims.UserID, claims.JTI)
	if err != nil || !valid {
		return nil, apierr.ErrTokenInvalid
	}

	user, err := uc.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, apierr.ErrUnauthorized
	}

	_ = uc.tokens.RevokeRefreshToken(ctx, claims.UserID, claims.JTI)

	return uc.issueTokens(ctx, user)
}

func (uc *UseCase) Logout(ctx context.Context, accessJTI, refreshJTI, userID string) error {
	_ = uc.tokens.BlacklistAccessToken(ctx, accessJTI, uc.jwtCfg.AccessExpiresIn)
	_ = uc.tokens.RevokeRefreshToken(ctx, userID, refreshJTI)
	return nil
}

func (uc *UseCase) Me(ctx context.Context, userID string) (*domain.User, error) {
	return uc.users.FindByID(ctx, userID)
}

func (uc *UseCase) issueTokens(ctx context.Context, user *domain.User) (*AuthResult, error) {
	pair, err := uc.jwtMgr.GeneratePair(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, apierr.ErrInternal
	}

	refreshClaims, _ := uc.jwtMgr.ParseRefresh(pair.RefreshToken)
	_ = uc.tokens.StoreRefreshToken(ctx, user.ID, refreshClaims.JTI, uc.jwtCfg.RefreshExpiresIn)

	return &AuthResult{
		User:         user,
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		AccessExp:    pair.AccessExp,
	}, nil
}
