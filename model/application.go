// Package model defines the core domain types.
package model

import "time"

// Status represents a user-defined application status (e.g. "Applied", "Interview").
type Status struct {
	ID    int64
	Name  string
	Color string // lipgloss color string, may be empty
}

// CustomField represents a user-defined extra column.
type CustomField struct {
	ID   int64
	Name string
	Type string // always "text" for now
}

// FieldValue holds the value of a CustomField for one Application.
type FieldValue struct {
	FieldID int64
	Name    string
	Value   string
}

// Application is a single job application record.
type Application struct {
	ID          int64
	Company     string
	Role        string
	Status      Status
	DateApplied time.Time
	URL         string
	Notes       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Fields      []FieldValue // custom field values
}
