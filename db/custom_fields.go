package db

import (
	"fmt"

	"github.com/louiesinadjan/tracker/model"
)

// ListCustomFields returns all custom fields ordered by id.
func (s *Store) ListCustomFields() ([]model.CustomField, error) {
	rows, err := s.db.Query(`SELECT id, name, type FROM custom_fields ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list custom fields: %w", err)
	}
	defer rows.Close()

	var out []model.CustomField
	for rows.Next() {
		var cf model.CustomField
		if err := rows.Scan(&cf.ID, &cf.Name, &cf.Type); err != nil {
			return nil, fmt.Errorf("scan custom field: %w", err)
		}
		out = append(out, cf)
	}
	return out, rows.Err()
}

// CreateCustomField adds a new text custom field.
func (s *Store) CreateCustomField(name string) (model.CustomField, error) {
	res, err := s.db.Exec(`INSERT INTO custom_fields (name, type) VALUES (?, 'text')`, name)
	if err != nil {
		return model.CustomField{}, fmt.Errorf("create custom field: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.CustomField{}, fmt.Errorf("last insert id: %w", err)
	}
	return model.CustomField{ID: id, Name: name, Type: "text"}, nil
}

// DeleteCustomField removes a custom field and all its application values (CASCADE).
func (s *Store) DeleteCustomField(id int64) error {
	_, err := s.db.Exec(`DELETE FROM custom_fields WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete custom field %d: %w", id, err)
	}
	return nil
}

// SetFieldValue upserts a value for one application + field pair.
func (s *Store) SetFieldValue(applicationID, fieldID int64, value string) error {
	_, err := s.db.Exec(`
		INSERT INTO application_fields (application_id, field_id, value)
		VALUES (?, ?, ?)
		ON CONFLICT (application_id, field_id) DO UPDATE SET value=excluded.value
	`, applicationID, fieldID, value)
	if err != nil {
		return fmt.Errorf("set field value: %w", err)
	}
	return nil
}

// GetFieldValues returns all custom field values for one application, joined with field names.
func (s *Store) GetFieldValues(applicationID int64) ([]model.FieldValue, error) {
	rows, err := s.db.Query(`
		SELECT cf.id, cf.name, COALESCE(af.value, '')
		FROM custom_fields cf
		LEFT JOIN application_fields af
		       ON af.field_id=cf.id AND af.application_id=?
		ORDER BY cf.id
	`, applicationID)
	if err != nil {
		return nil, fmt.Errorf("get field values: %w", err)
	}
	defer rows.Close()

	var out []model.FieldValue
	for rows.Next() {
		var fv model.FieldValue
		if err := rows.Scan(&fv.FieldID, &fv.Name, &fv.Value); err != nil {
			return nil, fmt.Errorf("scan field value: %w", err)
		}
		out = append(out, fv)
	}
	return out, rows.Err()
}
