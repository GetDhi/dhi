package schema

import "time"

type Space struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Collection struct {
	ID        string           `json:"id"`
	SpaceID   string           `json:"space_id"`
	Name      string           `json:"name"`
	Label     string           `json:"label"`
	Schema    CollectionSchema `json:"schema"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type CollectionSchema struct {
	Fields []FieldDefinition `json:"fields"`
}

type FieldDefinition struct {
	Name          string   `json:"name"`
	Label         string   `json:"label"`
	Type          string   `json:"type"`
	Required      bool     `json:"required"`
	Target        string   `json:"target,omitempty"`
	AllowedBlocks []string `json:"allowed_blocks,omitempty"`
}

type CreateSpaceInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type CreateCollectionInput struct {
	Name   string           `json:"name"`
	Label  string           `json:"label"`
	Schema CollectionSchema `json:"schema"`
}
