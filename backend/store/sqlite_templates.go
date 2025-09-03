package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Template operations

func (s *SQLiteStore) GetTemplate(ctx context.Context, templateID string) (*Template, error) {
	query := `SELECT template_id, name, prompt, active, tags, updated_at FROM templates WHERE template_id = ?`

	row := s.db.QueryRowContext(ctx, query, templateID)

	var template Template
	var updatedAtStr string
	var tags sql.NullString
	var active int

	err := row.Scan(&template.TemplateID, &template.Name, &template.Prompt, &active, &tags, &updatedAtStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("template not found: %s", templateID)
		}
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	template.Active = active == 1
	template.Tags = tags.String

	template.UpdatedAt, err = time.Parse(time.RFC3339, updatedAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse updated_at: %w", err)
	}

	return &template, nil
}

func (s *SQLiteStore) CreateTemplate(ctx context.Context, template *Template) error {
	query := `INSERT INTO templates (template_id, name, prompt, active, tags, updated_at) VALUES (?, ?, ?, ?, ?, ?)`

	active := 0
	if template.Active {
		active = 1
	}

	var tags interface{}
	if template.Tags != "" {
		tags = template.Tags
	}

	_, err := s.db.ExecContext(ctx, query, template.TemplateID, template.Name, template.Prompt, active, tags, template.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	return nil
}

func (s *SQLiteStore) UpdateTemplate(ctx context.Context, template *Template) error {
	query := `UPDATE templates SET name = ?, prompt = ?, active = ?, tags = ?, updated_at = ? WHERE template_id = ?`

	active := 0
	if template.Active {
		active = 1
	}

	var tags interface{}
	if template.Tags != "" {
		tags = template.Tags
	}

	result, err := s.db.ExecContext(ctx, query, template.Name, template.Prompt, active, tags, template.UpdatedAt.Format(time.RFC3339), template.TemplateID)
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("template not found: %s", template.TemplateID)
	}

	return nil
}

func (s *SQLiteStore) ListActiveTemplates(ctx context.Context) ([]*Template, error) {
	query := `SELECT template_id, name, prompt, active, tags, updated_at FROM templates WHERE active = 1 ORDER BY name`

	return s.listTemplates(ctx, query)
}

func (s *SQLiteStore) ListAllTemplates(ctx context.Context) ([]*Template, error) {
	query := `SELECT template_id, name, prompt, active, tags, updated_at FROM templates ORDER BY name`

	return s.listTemplates(ctx, query)
}

func (s *SQLiteStore) listTemplates(ctx context.Context, query string) ([]*Template, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	var templates []*Template

	for rows.Next() {
		var template Template
		var updatedAtStr string
		var tags sql.NullString
		var active int

		if err := rows.Scan(&template.TemplateID, &template.Name, &template.Prompt, &active, &tags, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.Active = active == 1
		template.Tags = tags.String

		template.UpdatedAt, err = time.Parse(time.RFC3339, updatedAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse updated_at: %w", err)
		}

		templates = append(templates, &template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate templates: %w", err)
	}

	return templates, nil
}
