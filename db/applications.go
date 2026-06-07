package db

import (
	"fmt"
	"time"

	"github.com/louiesinadjan/tracker/model"
)

// CreateApplicationInput holds the fields for creating a new application.
type CreateApplicationInput struct {
	Company     string
	Role        string
	StatusID    int64
	DateApplied string // YYYY-MM-DD
	URL         string
	Notes       string
}

// UpdateApplicationInput holds the fields for updating an existing application.
type UpdateApplicationInput struct {
	ID          int64
	Company     string
	Role        string
	StatusID    int64
	DateApplied string // YYYY-MM-DD
	URL         string
	Notes       string
}

// ListApplications returns all applications ordered by date_applied DESC.
func (s *Store) ListApplications() ([]model.Application, error) {
	rows, err := s.db.Query(`
		SELECT a.id, a.company, a.role,
		       st.id, st.name, st.color,
		       a.date_applied, a.url, a.notes, a.created_at, a.updated_at
		FROM applications a
		LEFT JOIN statuses st ON st.id = a.status_id
		ORDER BY a.date_applied DESC, a.id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	defer rows.Close()

	var apps []model.Application
	for rows.Next() {
		var a model.Application
		var dateStr, createdStr, updatedStr string
		if err := rows.Scan(
			&a.ID, &a.Company, &a.Role,
			&a.Status.ID, &a.Status.Name, &a.Status.Color,
			&dateStr, &a.URL, &a.Notes, &createdStr, &updatedStr,
		); err != nil {
			return nil, fmt.Errorf("scan application: %w", err)
		}
		a.DateApplied, _ = time.Parse("2006-01-02", dateStr)
		a.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
		a.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// CreateApplication inserts a new application and returns it with its assigned ID.
func (s *Store) CreateApplication(in CreateApplicationInput) (model.Application, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO applications (company, role, status_id, date_applied, url, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, in.Company, in.Role, in.StatusID, in.DateApplied, in.URL, in.Notes, now, now)
	if err != nil {
		return model.Application{}, fmt.Errorf("create application: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Application{}, fmt.Errorf("last insert id: %w", err)
	}

	apps, err := s.ListApplications()
	if err != nil {
		return model.Application{}, err
	}
	for _, a := range apps {
		if a.ID == id {
			return a, nil
		}
	}
	return model.Application{}, fmt.Errorf("application %d not found after insert", id)
}

// UpdateApplication updates a single application by ID.
func (s *Store) UpdateApplication(in UpdateApplicationInput) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE applications
		SET company=?, role=?, status_id=?, date_applied=?, url=?, notes=?, updated_at=?
		WHERE id=?
	`, in.Company, in.Role, in.StatusID, in.DateApplied, in.URL, in.Notes, now, in.ID)
	if err != nil {
		return fmt.Errorf("update application %d: %w", in.ID, err)
	}
	return nil
}

// DeleteApplication removes an application by ID.
func (s *Store) DeleteApplication(id int64) error {
	_, err := s.db.Exec(`DELETE FROM applications WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete application %d: %w", id, err)
	}
	return nil
}
