package service

import (
	"yulai-canvas/backend/internal/model"
	"yulai-canvas/backend/internal/repository"
)

type PromptListResponse struct {
	Items      []model.Prompt `json:"items"`
	Tags       []string       `json:"tags"`
	Categories []string       `json:"categories"`
	Total      int64          `json:"total"`
}

type PromptService struct {
	repo *repository.PromptRepo
}

func NewPromptService() *PromptService {
	return &PromptService{repo: repository.NewPromptRepo()}
}

func (s *PromptService) List(keyword string, tags []string, category string, page, pageSize int) (*PromptListResponse, error) {
	result, err := s.repo.List(repository.PromptQuery{
		Keyword:  keyword,
		Tags:     tags,
		Category: category,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	// Collect all distinct tags (without tag filter, to show all available tags)
	allTags, err := s.collectTags(keyword, category)
	if err != nil {
		return nil, err
	}

	// Collect all distinct categories
	allCategories, err := s.collectCategories()
	if err != nil {
		return nil, err
	}

	return &PromptListResponse{
		Items:      result.Items,
		Tags:       allTags,
		Categories: allCategories,
		Total:      result.Total,
	}, nil
}

func (s *PromptService) collectTags(keyword, category string) ([]string, error) {
	// If there's no keyword and no category filter, return all tags directly
	if keyword == "" && category == "" {
		return s.repo.AllTags()
	}

	// Otherwise, we need to find tags from filtered results
	result, err := s.repo.List(repository.PromptQuery{
		Keyword:  keyword,
		Tags:     []string{},
		Category: category,
		Page:     1,
		PageSize: 100000, // large page to get all
	})
	if err != nil {
		return nil, err
	}

	tagSet := make(map[string]struct{})
	for _, item := range result.Items {
		for _, t := range item.Tags {
			tagSet[t] = struct{}{}
		}
	}
	tags := make([]string, 0, len(tagSet))
	for t := range tagSet {
		tags = append(tags, t)
	}
	return tags, nil
}

func (s *PromptService) collectCategories() ([]string, error) {
	cats, err := s.repo.AllCategories()
	if err != nil {
		return nil, err
	}
	return append([]string{"全部"}, cats...), nil
}
