package repository

import (
	"encoding/json"

	"yulai-canvas/backend/internal/database"
	"yulai-canvas/backend/internal/model"

	"gorm.io/gorm"
)

type PromptQuery struct {
	Keyword  string
	Tags     []string
	Category string
	Page     int
	PageSize int
}

type PromptListResult struct {
	Items []model.Prompt
	Total int64
}

type PromptRepo struct {
	db *gorm.DB
}

func NewPromptRepo() *PromptRepo {
	return &PromptRepo{db: database.DB}
}

func (r *PromptRepo) List(q PromptQuery) (*PromptListResult, error) {
	query := r.db.Model(&model.Prompt{})

	if q.Category != "" {
		query = query.Where("category = ?", q.Category)
	}

	if len(q.Tags) > 0 {
		for _, tag := range q.Tags {
			query = query.Where("JSON_CONTAINS(tags, ?)", `"`+tag+`"`)
		}
	}

	if q.Keyword != "" {
		kw := "%" + q.Keyword + "%"
		query = query.Where("(title LIKE ? OR prompt LIKE ? OR category LIKE ?)", kw, kw, kw)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}

	var items []model.Prompt
	if err := query.Order("id ASC").Offset((q.Page-1)*q.PageSize).Limit(q.PageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &PromptListResult{Items: items, Total: total}, nil
}

func (r *PromptRepo) AllTags() ([]string, error) {
	rows, err := r.db.Model(&model.Prompt{}).
		Select("DISTINCT tags").
		Where("tags IS NOT NULL AND tags != '[]'").
		Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tagSet := make(map[string]struct{})
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			continue
		}
		var tags []string
		if err := json.Unmarshal([]byte(raw), &tags); err != nil {
			continue
		}
		for _, t := range tags {
			tagSet[t] = struct{}{}
		}
	}

	result := make([]string, 0, len(tagSet))
	for t := range tagSet {
		result = append(result, t)
	}
	return result, nil
}

func (r *PromptRepo) AllCategories() ([]string, error) {
	var result []string
	if err := r.db.Model(&model.Prompt{}).
		Select("DISTINCT category").
		Where("category IS NOT NULL AND category != ''").
		Order("category ASC").
		Pluck("category", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PromptRepo) IsEmpty() (bool, error) {
	var count int64
	if err := r.db.Model(&model.Prompt{}).Count(&count).Error; err != nil {
		return false, err
	}
	return count == 0, nil
}

func (r *PromptRepo) Upsert(p *model.Prompt) error {
	return r.db.Where("source_id = ?", p.SourceID).Assign(p).FirstOrCreate(&model.Prompt{}).Error
}
