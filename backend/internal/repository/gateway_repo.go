package repository

import (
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
