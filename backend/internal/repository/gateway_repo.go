package repository

import (
	"encoding/json"
	"strings"
	"time"

	"yulai-canvas/backend/internal/database"
	"yulai-canvas/backend/internal/model"

	"gorm.io/gorm"
)

const (
	gatewayRoleAdminUser        = 10
	gatewayUserStatusEnabled    = 1
	gatewayTokenStatusEnabled   = 1
	gatewayChannelStatusEnabled = 1
	gatewayModelMetaStatusOn    = 1
)

// 端点类型常量（与网关 constant/endpoint_type.go 对齐）
const (
	epOpenAI          = "openai"
	epOpenAIResponse  = "openai-response"
	epAnthropic       = "anthropic"
	epGemini          = "gemini"
	epJinaRerank      = "jina-rerank"
	epImageGeneration = "image-generation"
	epOpenAIVideo     = "openai-video"
)

// 渠道类型常量（与网关 constant/channel.go 对齐，仅取会影响端点判定的类型）
const (
	channelTypeAnthropic  = 14
	channelTypeOpenRouter = 20
	channelTypeGemini     = 24
	channelTypeAws        = 33
	channelTypeJina       = 38
	channelTypeVertexAi   = 41
	channelTypeXai        = 48
	channelTypeSora       = 55
)

type GatewayRepo struct {
	db *gorm.DB
}

func NewGatewayRepo() *GatewayRepo {
	return &GatewayRepo{db: database.DB}
}

func (r *GatewayRepo) UserByID(userID int) (*model.GatewayUser, error) {
	var user model.GatewayUser
	if err := r.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GatewayRepo) UserGroup(groupID *int) (*model.GatewayUserGroup, error) {
	if groupID == nil || *groupID <= 0 {
		return nil, nil
	}
	var group model.GatewayUserGroup
	if err := r.db.First(&group, *groupID).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *GatewayRepo) EnabledChannelGroupNames(ownerID int) ([]string, error) {
	var groups []model.GatewayChannelGroup
	query := r.db.Model(&model.GatewayChannelGroup{}).Where("enabled = ?", true)
	if ownerID > 0 {
		query = query.Where("create_by = ?", ownerID)
	} else {
		query = query.Where("create_by IS NULL")
	}
	if err := query.Order("id DESC").Find(&groups).Error; err != nil {
		return nil, err
	}
	names := make([]string, 0, len(groups))
	for _, group := range groups {
		if strings.TrimSpace(group.Name) != "" {
			names = append(names, group.Name)
		}
	}
	return names, nil
}

func (r *GatewayRepo) ModelsForGroups(ownerID int, groups []string) ([]string, error) {
	if len(groups) == 0 {
		return []string{}, nil
	}
	query := r.db.Table("abilities").
		Select("DISTINCT abilities.model").
		Joins("JOIN channels ON channels.id = abilities.channel_id").
		Where("abilities.enabled = ? AND channels.status = ?", true, gatewayChannelStatusEnabled).
		Where("abilities.`group` IN ?", groups)
	if ownerID > 0 {
		query = query.Where("channels.create_by = ?", ownerID)
	} else {
		query = query.Where("channels.create_by IS NULL")
	}
	var models []string
	if err := query.Order("abilities.model ASC").Pluck("abilities.model", &models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// abilityChannelRow 承载 abilities JOIN channels 的中间结果。
type abilityChannelRow struct {
	Model       string
	ChannelType int
}

// ModelEndpointsForGroups 直连共享库计算每个候选模型支持的端点类型集合。
// 复刻网关 model/pricing.go 的合并逻辑：
//  1. 遍历 enabled abilities（限定分组 + owner），按 channels.type 计算渠道默认端点；
//  2. 若 model_metas 存在该模型的自定义 endpoints（JSON），则整体覆盖默认端点。
//
// 返回 map[model]map[endpointType]struct{}，供服务层分类使用。
func (r *GatewayRepo) ModelEndpointsForGroups(ownerID int, groups []string) (map[string]map[string]struct{}, error) {
	result := make(map[string]map[string]struct{})
	if len(groups) == 0 {
		return result, nil
	}

	// 1) 候选模型 + 渠道类型
	query := r.db.Table("abilities").
		Select("abilities.model AS model, channels.type AS channel_type").
		Joins("JOIN channels ON channels.id = abilities.channel_id").
		Where("abilities.enabled = ? AND channels.status = ?", true, gatewayChannelStatusEnabled).
		Where("abilities.`group` IN ?", groups)
	if ownerID > 0 {
		query = query.Where("channels.create_by = ?", ownerID)
	} else {
		query = query.Where("channels.create_by IS NULL")
	}
	var rows []abilityChannelRow
	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		modelName := strings.TrimSpace(row.Model)
		if modelName == "" {
			continue
		}
		set, ok := result[modelName]
		if !ok {
			set = make(map[string]struct{})
			result[modelName] = set
		}
		for _, ep := range defaultEndpointTypesByChannelType(row.ChannelType, modelName) {
			set[ep] = struct{}{}
		}
	}

	if len(result) == 0 {
		return result, nil
	}

	// 2) 模型自定义端点覆盖
	modelNames := make([]string, 0, len(result))
	for name := range result {
		modelNames = append(modelNames, name)
	}
	var metas []model.GatewayModelMeta
	if err := r.db.Model(&model.GatewayModelMeta{}).
		Where("model_name IN ? AND status = ?", modelNames, gatewayModelMetaStatusOn).
		Find(&metas).Error; err != nil {
		return nil, err
	}
	for _, meta := range metas {
		raw := strings.TrimSpace(meta.Endpoints)
		if raw == "" {
			continue
		}
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			continue
		}
		override := make(map[string]struct{}, len(parsed))
		for k := range parsed {
			key := strings.ToLower(strings.TrimSpace(k))
			if key == "" {
				continue
			}
			override[key] = struct{}{}
		}
		// 若配置有效则整体替换默认端点（与网关一致，不做合并）
		if len(override) > 0 {
			result[meta.ModelName] = override
		}
	}

	return result, nil
}

// defaultEndpointTypesByChannelType 复刻网关 common.GetEndpointTypesByChannelType。
// 所有渠道默认支持 openai 端点；图片生成模型额外前置 image-generation。
func defaultEndpointTypesByChannelType(channelType int, modelName string) []string {
	var eps []string
	switch channelType {
	case channelTypeJina:
		eps = []string{epJinaRerank}
	case channelTypeAws, channelTypeAnthropic:
		eps = []string{epAnthropic, epOpenAI}
	case channelTypeVertexAi, channelTypeGemini:
		eps = []string{epGemini, epOpenAI}
	case channelTypeOpenRouter:
		eps = []string{epOpenAI}
	case channelTypeXai:
		eps = []string{epOpenAI, epOpenAIResponse}
	case channelTypeSora:
		eps = []string{epOpenAIVideo}
	default:
		eps = []string{epOpenAI}
	}
	if isImageGenerationModelName(modelName) {
		eps = append([]string{epImageGeneration}, eps...)
	}
	return eps
}

// imageGenerationModelKeywords 复刻网关 common.ImageGenerationModels。
var imageGenerationModelKeywords = []string{
	"dall-e-3", "dall-e-2", "gpt-image-1", "flux-", "flux.1-",
}

func isImageGenerationModelName(modelName string) bool {
	name := strings.ToLower(modelName)
	for _, kw := range imageGenerationModelKeywords {
		if strings.Contains(name, kw) {
			return true
		}
	}
	// prefix:imagen-
	if strings.HasPrefix(name, "imagen-") {
		return true
	}
	return false
}

func (r *GatewayRepo) Tokens(userID int) ([]model.GatewayToken, error) {
	var tokens []model.GatewayToken
	now := time.Now().Unix()
	err := r.db.Model(&model.GatewayToken{}).
		Where("user_id = ? AND status = ? AND (expired_time = -1 OR expired_time > ?)", userID, gatewayTokenStatusEnabled, now).
		Order("id DESC").
		Find(&tokens).Error
	return tokens, err
}

func (r *GatewayRepo) FirstRelayToken(userID int) (string, error) {
	tokens, err := r.Tokens(userID)
	if err != nil || len(tokens) == 0 {
		return "", err
	}
	return tokens[0].Key, nil
}

func (r *GatewayRepo) RelayTokenByID(userID int, tokenID int) (string, error) {
	var token model.GatewayToken
	now := time.Now().Unix()
	err := r.db.Model(&model.GatewayToken{}).
		Where("id = ? AND user_id = ? AND status = ? AND (expired_time = -1 OR expired_time > ?)", tokenID, userID, gatewayTokenStatusEnabled, now).
		First(&token).Error
	return token.Key, err
}

func GatewayUserEnabled(user *model.GatewayUser) bool {
	return user != nil && user.ID > 0 && user.Status == gatewayUserStatusEnabled
}

func GatewayOwnerID(user *model.GatewayUser) int {
	if user == nil || user.ID <= 0 {
		return 0
	}
	if user.Role >= gatewayRoleAdminUser {
		return user.ID
	}
	if user.CreateBy != nil && *user.CreateBy > 0 {
		return *user.CreateBy
	}
	return 0
}
