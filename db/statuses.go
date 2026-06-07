package db

import (
	"fmt"

	"github.com/louiesinadjan/tracker/model"
)

// ListStatuses returns all statuses ordered by id.
func (s *Store) ListStatuses() ([]model.Status, error) {
	rows, err := s.db.Query(`SELECT id, name, color FROM statuses ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list statuses: %w", err)
	}
	defer rows.Close()

	var out []model.Status
	for rows.Next() {
		var st model.Status
		if err := rows.Scan(&st.ID, &st.Name, &st.Color); err != nil {
			return nil, fmt.Errorf("scan status: %w", err)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// CreateStatus inserts a new status and returns it.
func (s *Store) CreateStatus(name, color string) (model.Status, error) {
	res, err := s.db.Exec(`INSERT INTO statuses (name, color) VALUES (?, ?)`, name, color)
	if err != nil {
		return model.Status{}, fmt.Errorf("create status: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Status{}, fmt.Errorf("last insert id: %w", err)
	}
	return model.Status{ID: id, Name: name, Color: color}, nil
}

// UpdateStatus updates name and color for the given status ID.
func (s *Store) UpdateStatus(id int64, name, color string) error {
	_, err := s.db.Exec(`UPDATE statuses SET name=?, color=? WHERE id=?`, name, color, id)
	if err != nil {
		return fmt.Errorf("update status %d: %w", id, err)
	}
	return nil
}

// DeleteStatus removes a status by ID.
func (s *Store) DeleteStatus(id int64) error {
	_, err := s.db.Exec(`DELETE FROM statuses WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete status %d: %w", id, err)
	}
	return nil
}

// StatusInUseCount returns how many applications reference the given status ID.
func (s *Store) StatusInUseCount(id int64) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM applications WHERE status_id=?`, id).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("status in use count: %w", err)
	}
	return count, nil
}
