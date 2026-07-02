package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// Strings is a JSON string array for GORM.
type Strings []string

func (s *Strings) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal Strings: not bytes")
	}
	return json.Unmarshal(bytes, s)
}

func (s Strings) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	return json.Marshal(s)
}

// Prompt represents a prompt record from the prompt library.
type Prompt struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	SourceID  string    `gorm:"column:source_id;type:varchar(100);not null;uniqueIndex:uk_source_id;comment:原始来源ID" json:"sourceId"`
	Title     string    `gorm:"type:varchar(500);not null" json:"title"`
	CoverURL  string    `gorm:"column:cover_url;type:text" json:"coverUrl"`
	Prompt    string    `gorm:"type:text;not null" json:"prompt"`
	Tags      Strings   `gorm:"type:json" json:"tags"`
	Category  string    `gorm:"type:varchar(100)" json:"category"`
	GithubURL string    `gorm:"column:github_url;type:text" json:"githubUrl"`
	Preview   string    `gorm:"type:text" json:"preview"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3)" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3)" json:"updatedAt"`
}

func (Prompt) TableName() string {
	return "canvas_prompts"
}
