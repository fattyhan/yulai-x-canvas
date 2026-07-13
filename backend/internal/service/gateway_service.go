package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"yulai-canvas/backend/internal/config"
	"yulai-canvas/backend/internal/model"
	"yulai-canvas/backend/internal/repository"
)

const CanvasSessionCookie = "canvas_session"

var ErrUnauthorized = errors.New("unauthorized")

type GatewayService struct {
	cfg  *config.Config
	repo *repository.GatewayRepo
	http *http.Client
}

type CanvasSession struct {
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	Role      int    `json:"role"`
	GroupID   int    `json:"group_id"`
	GroupKey  string `json:"group_key"`
	ExpiresAt int64  `json:"expires_at"`
}

type GatewayConfigUser struct {
	ID         int    `json:"id"`
	Username   string `json:"username"`
	GroupID    int    `json:"group_id"`
	GroupKey   string `json:"group_key"`
	GroupLabel string `json:"group_label"`
	Quota      int    `json:"quota"`
	UsedQuota  int    `json:"used_quota"`
}

type GatewayConfigToken struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	Key                string `json:"key"`
	Status             int    `json:"status"`
	Group              string `json:"group"`
	ExpiredTime        int64  `json:"expired_time"`
	UnlimitedQuota     bool   `json:"unlimited_quota"`
	ModelLimitsEnabled bool   `json:"model_limits_enabled"`
}

type GatewayConfigPermissions struct {
	ImageGenerate bool `json:"image_generate"`
	VideoGenerate bool `json:"video_generate"`
}

type GatewayChannelConfig struct {
	User                      GatewayConfigUser        `json:"user"`
	Groups                    []string                 `json:"groups"`
	Keys                      []GatewayConfigToken     `json:"keys"`
	DefaultKeyID              int                      `json:"default_key_id"`
	Models                    []string                 `json:"models"`
	ImageModels               []string                 `json:"image_models"`
	VideoModels               []string                 `json:"video_models"`
	TextModels                []string                 `json:"text_models"`
	AudioModels               []string                 `json:"audio_models"`
	Permissions               GatewayConfigPermissions `json:"permissions"`
	RelayBaseURL              string                   `json:"relay_base_url"`
	GatewayBaseURL            string                   `json:"gateway_base_url"`
	GatewayWebBaseURL         string                   `json:"gateway_web_base_url"`
	GatewayAPIBaseURL         string                   `json:"gateway_api_base_url"`
	GatewayRelayTargetBaseURL string                   `json:"gateway_relay_target_base_url"`
	HasRelayToken             bool                     `json:"has_relay_token"`
}

type gatewayEnvelope[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type gatewayOAuthToken struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     int    `json:"role"`
	GroupID  int    `json:"group_id"`
	GroupKey string `json:"group_key"`
}

func NewGatewayService(cfg *config.Config) *GatewayService {
	return &GatewayService{
		cfg:  cfg,
		repo: repository.NewGatewayRepo(),
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

func NewOAuthState() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (s *GatewayService) ExchangeGatewayCode(ctx context.Context, code string) (*CanvasSession, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrUnauthorized
	}
	body, _ := json.Marshal(map[string]string{"code": code})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.GatewayAPIBaseURL+"/api/canvas/v1/oauth/token", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var payload gatewayEnvelope[gatewayOAuthToken]
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 || !payload.Success {
		return nil, fmt.Errorf("gateway oauth exchange failed: %s", payload.Message)
	}
	user, err := s.repo.UserByID(payload.Data.UserID)
	if err != nil {
		return nil, err
	}
	if !repository.GatewayUserEnabled(user) {
		return nil, ErrUnauthorized
	}
	return &CanvasSession{
		UserID:    payload.Data.UserID,
		Username:  payload.Data.Username,
		Role:      payload.Data.Role,
		GroupID:   payload.Data.GroupID,
		GroupKey:  payload.Data.GroupKey,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour).Unix(),
	}, nil
}

func (s *GatewayService) BuildGatewayConfig(userID int, relayBaseURL string) (*GatewayChannelConfig, error) {
	user, err := s.repo.UserByID(userID)
	if err != nil {
		return nil, err
	}
	if !repository.GatewayUserEnabled(user) {
		return nil, ErrUnauthorized
	}
	userGroup, err := s.repo.UserGroup(user.GroupID)
	if err != nil {
		return nil, err
	}
	groupKey, groupLabel := gatewayUserGroupLabels(userGroup)
	ownerID := repository.GatewayOwnerID(user)
	groups, err := s.repo.EnabledChannelGroupNames(ownerID)
	if err != nil {
		return nil, err
	}
	sort.Strings(groups)
	models, err := s.repo.ModelsForGroups(ownerID, groups)
	if err != nil {
		return nil, err
	}
	tokens, err := s.repo.Tokens(user.ID)
	if err != nil {
		return nil, err
	}
	keys := make([]GatewayConfigToken, 0, len(tokens))
	defaultKeyID := 0
	for _, token := range tokens {
		if defaultKeyID == 0 {
			defaultKeyID = token.ID
		}
		keys = append(keys, GatewayConfigToken{
			ID:                 token.ID,
			Name:               token.Name,
			Key:                maskTokenKey(token.Key),
			Status:             token.Status,
			Group:              token.Group,
			ExpiredTime:        token.ExpiredTime,
			UnlimitedQuota:     token.UnlimitedQuota,
			ModelLimitsEnabled: token.ModelLimitsEnabled,
		})
	}
	// 直连共享库计算模型端点类型（与网关 pricing 合并逻辑一致），失败时回退关键字判断
	endpointTypes, err := s.repo.ModelEndpointsForGroups(ownerID, groups)
	if err != nil {
		endpointTypes = nil
	}
	imageModels := filterModelsByCapability(models, "image", endpointTypes)
	videoModels := filterModelsByCapability(models, "video", endpointTypes)
	textModels := filterModelsByCapability(models, "text", endpointTypes)
	audioModels := filterModelsByCapability(models, "audio", endpointTypes)
	return &GatewayChannelConfig{
		User: GatewayConfigUser{
			ID:         user.ID,
			Username:   user.Username,
			GroupID:    groupIDValue(user.GroupID),
			GroupKey:   groupKey,
			GroupLabel: groupLabel,
			Quota:      user.Quota,
			UsedQuota:  user.UsedQuota,
		},
		Groups:                    groups,
		Keys:                      keys,
		DefaultKeyID:              defaultKeyID,
		Models:                    uniqueStrings(models),
		ImageModels:               imageModels,
		VideoModels:               videoModels,
		TextModels:                textModels,
		AudioModels:               audioModels,
		Permissions:               GatewayConfigPermissions{ImageGenerate: len(imageModels) > 0, VideoGenerate: len(videoModels) > 0},
		RelayBaseURL:              strings.TrimRight(relayBaseURL, "/"),
		GatewayBaseURL:            s.cfg.GatewayAPIBaseURL,
		GatewayWebBaseURL:         s.cfg.GatewayWebBaseURL,
		GatewayAPIBaseURL:         s.cfg.GatewayAPIBaseURL,
		GatewayRelayTargetBaseURL: s.cfg.GatewayRelayBaseURL,
		HasRelayToken:             len(tokens) > 0,
	}, nil
}

func (s *GatewayService) RelayToken(userID int, tokenID int) (string, error) {
	var token string
	var err error
	if tokenID > 0 {
		token, err = s.repo.RelayTokenByID(userID, tokenID)
	} else {
		token, err = s.repo.FirstRelayToken(userID)
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(token) == "" {
		return "", ErrUnauthorized
	}
	return token, nil
}

func EncodeSession(session CanvasSession, secret string) (string, error) {
	data, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(data)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + sig, nil
}

func DecodeSession(value string, secret string) (*CanvasSession, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return nil, ErrUnauthorized
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return nil, ErrUnauthorized
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrUnauthorized
	}
	var session CanvasSession
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, ErrUnauthorized
	}
	if session.UserID <= 0 || time.Now().Unix() > session.ExpiresAt {
		return nil, ErrUnauthorized
	}
	return &session, nil
}

func gatewayUserGroupLabels(group *model.GatewayUserGroup) (string, string) {
	if group == nil {
		return "", ""
	}
	label := strings.TrimSpace(group.DisplayName)
	if label == "" {
		label = group.Name
	}
	return group.Name, label
}

func groupIDValue(groupID *int) int {
	if groupID == nil {
		return 0
	}
	return *groupID
}

func maskTokenKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	if len(key) <= 4 {
		return strings.Repeat("*", len(key))
	}
	if len(key) <= 8 {
		return key[:2] + "****" + key[len(key)-2:]
	}
	return key[:4] + "**********" + key[len(key)-4:]
}

// 端点类型常量（与网关 constant/endpoint_type.go 对齐）
const (
	endpointImageGeneration = "image-generation"
	endpointOpenAIVideo     = "openai-video"
	endpointVideoGeneration = "video-generation"
)

// filterModelsByCapability 按能力分桶。
// 优先使用网关下发的 supported_endpoint_types（endpointTypes[model]）判断；
// 若某模型没有端点信息，则回退到基于模型名关键字的判断。
func filterModelsByCapability(models []string, capability string, endpointTypes map[string]map[string]struct{}) []string {
	filtered := make([]string, 0)
	for _, modelName := range uniqueStrings(models) {
		if capabilityByEndpoint(modelName, capability, endpointTypes) {
			filtered = append(filtered, modelName)
		}
	}
	return filtered
}

// capabilityByEndpoint 判断某模型是否属于指定能力桶。
func capabilityByEndpoint(modelName string, capability string, endpointTypes map[string]map[string]struct{}) bool {
	eps, hasEP := endpointTypes[modelName]

	isImage := func() bool {
		if hasEP {
			if _, ok := eps[endpointImageGeneration]; ok {
				return true
			}
		}
		// 端点集合缺少专用图片端点（如渠道默认仅下发 openai 端点）时，
		// 回退到模型名关键字判断，避免漏判。
		return isImageModel(modelName)
	}
	isVideo := func() bool {
		if hasEP {
			if _, ok := eps[endpointOpenAIVideo]; ok {
				return true
			}
			if _, ok := eps[endpointVideoGeneration]; ok {
				return true
			}
		}
		// 端点集合缺少专用视频端点（如 seedance 挂在火山渠道，默认端点仅含 openai）时，
		// 回退到模型名关键字判断，避免视频模型漏进视频桶。
		return isVideoModel(modelName)
	}
	isAudio := func() bool {
		// 网关暂无独立音频端点，音频始终按关键字判断
		return isAudioModel(modelName)
	}

	switch capability {
	case "image":
		return isImage() && !isVideo()
	case "video":
		return isVideo()
	case "audio":
		return isAudio()
	default: // text：非图片、非视频、非音频
		return !isImage() && !isVideo() && !isAudio()
	}
}

func isImageModel(modelName string) bool {
	value := strings.ToLower(modelName)
	return !isVideoModel(value) && !isAudioModel(value) && (strings.Contains(value, "seedream") || strings.Contains(value, "gpt-image") || strings.Contains(value, "image") || strings.Contains(value, "dall-e") || strings.Contains(value, "dalle") || strings.Contains(value, "imagen") || strings.Contains(value, "flux") || strings.Contains(value, "sdxl") || strings.Contains(value, "stable-diffusion") || strings.Contains(value, "midjourney"))
}

func isVideoModel(modelName string) bool {
	value := strings.ToLower(modelName)
	return strings.Contains(value, "seedance") || strings.Contains(value, "video") || strings.Contains(value, "sora") || strings.Contains(value, "veo") || strings.Contains(value, "kling") || strings.Contains(value, "wan") || strings.Contains(value, "hailuo")
}

func isAudioModel(modelName string) bool {
	value := strings.ToLower(modelName)
	return strings.Contains(value, "audio") || strings.Contains(value, "tts") || strings.Contains(value, "speech") || strings.Contains(value, "voice") || strings.Contains(value, "music") || strings.Contains(value, "sound")
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
