package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/config"
	"vkquiz/shared/sqlc"
)

type AuthService struct {
	q   *sqlc.Queries
	cfg *config.Config
}

func NewAuthService(q *sqlc.Queries, cfg *config.Config) *AuthService {
	return &AuthService{q: q, cfg: cfg}
}

type VKLoginParams struct {
	Code         string
	CodeVerifier string
	DeviceID     string
	State        string
	RedirectURI  string
}

type vkTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	UserID       int64  `json:"user_id"`
	State        string `json:"state"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

type vkUserInfoResponse struct {
	User struct {
		UserID    string `json:"user_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Avatar    string `json:"avatar"`
	} `json:"user"`
	Error     string `json:"error"`
	ErrorDesc string `json:"error_description"`
}

func (s *AuthService) VKLogin(ctx context.Context, p VKLoginParams) (sqlc.User, uuid.UUID, error) {
	if p.RedirectURI == "" {
		p.RedirectURI = s.cfg.VKRedirectURI
	}

	tokenResp, err := s.exchangeVKCode(p)
	if err != nil {
		return sqlc.User{}, uuid.Nil, apierr.Internal(fmt.Errorf("vk token exchange: %w", err))
	}
	if tokenResp.Error != "" {
		return sqlc.User{}, uuid.Nil, apierr.BadRequest(fmt.Sprintf("VK auth failed: %s", tokenResp.ErrorDesc))
	}

	userInfo, err := s.fetchVKUserInfo(tokenResp.AccessToken)
	if err != nil {
		return sqlc.User{}, uuid.Nil, apierr.Internal(fmt.Errorf("vk user info: %w", err))
	}
	if userInfo.Error != "" {
		return sqlc.User{}, uuid.Nil, apierr.Internal(fmt.Errorf("vk user info: %s", userInfo.ErrorDesc))
	}

	displayName := strings.TrimSpace(userInfo.User.FirstName + " " + userInfo.User.LastName)
	if displayName == "" {
		displayName = fmt.Sprintf("User %d", tokenResp.UserID)
	}

	var avatarURL *string
	if userInfo.User.Avatar != "" {
		avatarURL = &userInfo.User.Avatar
	}

	vkID := tokenResp.UserID
	user, err := s.q.UpsertUserByVKID(ctx, sqlc.UpsertUserByVKIDParams{
		VkID:        &vkID,
		DisplayName: displayName,
		AvatarUrl:   avatarURL,
	})
	if err != nil {
		return sqlc.User{}, uuid.Nil, apierr.Internal(fmt.Errorf("upsert user: %w", err))
	}

	sessionID, err := s.createSession(ctx, user.ID)
	if err != nil {
		return sqlc.User{}, uuid.Nil, err
	}

	return user, sessionID, nil
}

func (s *AuthService) GuestLogin(ctx context.Context, displayName string) (sqlc.User, uuid.UUID, error) {
	user, err := s.q.CreateGuestUser(ctx, sqlc.CreateGuestUserParams{
		DisplayName: displayName,
		AvatarUrl:   nil,
	})
	if err != nil {
		return sqlc.User{}, uuid.Nil, apierr.Internal(fmt.Errorf("create guest user: %w", err))
	}

	sessionID, err := s.createSession(ctx, user.ID)
	if err != nil {
		return sqlc.User{}, uuid.Nil, err
	}

	return user, sessionID, nil
}

func (s *AuthService) Logout(ctx context.Context, sessionID uuid.UUID) error {
	return s.q.DeleteSession(ctx, sessionID)
}

func (s *AuthService) GetUser(ctx context.Context, userID uuid.UUID) (sqlc.User, error) {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return sqlc.User{}, apierr.NotFound("user not found")
	}
	return user, nil
}

func (s *AuthService) createSession(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	session, err := s.q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.cfg.SessionDuration),
	})
	if err != nil {
		return uuid.Nil, apierr.Internal(fmt.Errorf("create session: %w", err))
	}
	return session.ID, nil
}

func (s *AuthService) exchangeVKCode(p VKLoginParams) (*vkTokenResponse, error) {
	params := url.Values{}
	params.Set("grant_type", "authorization_code")
	params.Set("code_verifier", p.CodeVerifier)
	params.Set("redirect_uri", p.RedirectURI)
	params.Set("code", p.Code)
	params.Set("client_id", s.cfg.VKClientID)
	params.Set("device_id", p.DeviceID)
	params.Set("state", p.State)

	resp, err := http.PostForm("https://id.vk.ru/oauth2/auth", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tokenResp vkTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("unmarshal token response (status %d, body: %s): %w", resp.StatusCode, truncate(body, 512), err)
	}
	return &tokenResp, nil
}

func (s *AuthService) fetchVKUserInfo(accessToken string) (*vkUserInfoResponse, error) {
	params := url.Values{}
	params.Set("client_id", s.cfg.VKClientID)
	params.Set("access_token", accessToken)

	resp, err := http.PostForm("https://id.vk.ru/oauth2/user_info", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result vkUserInfoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal user_info response (status %d, body: %s): %w", resp.StatusCode, truncate(body, 512), err)
	}
	return &result, nil
}

func truncate(b []byte, max int) string {
	if len(b) <= max {
		return string(b)
	}
	return string(b[:max]) + "..."
}
