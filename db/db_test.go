package db_test

import (
	"testing"

	"github.com/louiesinadjan/tracker/db"
)

func TestOpen_CreatesSchema(t *testing.T) {
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	statuses, err := store.ListStatuses()
	if err != nil {
		t.Fatalf("ListStatuses: %v", err)
	}
	if len(statuses) == 0 {
		t.Fatal("expected seeded statuses, got none")
	}
}

func TestApplicationCRUD(t *testing.T) {
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	statuses, _ := store.ListStatuses()
	statusID := statuses[0].ID

	t.Run("create and list", func(t *testing.T) {
		app := db.CreateApplicationInput{
			Company:     "Acme",
			Role:        "Engineer",
			StatusID:    statusID,
			DateApplied: "2026-06-01",
			URL:         "https://acme.io/jobs/1",
			Notes:       "referral",
		}
		created, err := store.CreateApplication(app)
		if err != nil {
			t.Fatalf("CreateApplication: %v", err)
		}
		if created.ID == 0 {
			t.Fatal("expected non-zero ID")
		}

		list, err := store.ListApplications()
		if err != nil {
			t.Fatalf("ListApplications: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 application, got %d", len(list))
		}
		if list[0].Company != "Acme" {
			t.Errorf("expected Company=Acme, got %q", list[0].Company)
		}
	})

	t.Run("update", func(t *testing.T) {
		list, _ := store.ListApplications()
		app := list[0]

		err := store.UpdateApplication(db.UpdateApplicationInput{
			ID:          app.ID,
			Company:     "NewCo",
			Role:        app.Role,
			StatusID:    app.Status.ID,
			DateApplied: "2026-06-01",
			URL:         app.URL,
			Notes:       app.Notes,
		})
		if err != nil {
			t.Fatalf("UpdateApplication: %v", err)
		}

		list, _ = store.ListApplications()
		if list[0].Company != "NewCo" {
			t.Errorf("expected Company=NewCo after update, got %q", list[0].Company)
		}
	})

	t.Run("delete", func(t *testing.T) {
		list, _ := store.ListApplications()
		if err := store.DeleteApplication(list[0].ID); err != nil {
			t.Fatalf("DeleteApplication: %v", err)
		}
		list, _ = store.ListApplications()
		if len(list) != 0 {
			t.Fatalf("expected 0 applications after delete, got %d", len(list))
		}
	})
}

func TestStatusCRUD(t *testing.T) {
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	t.Run("list seeded statuses", func(t *testing.T) {
		statuses, err := store.ListStatuses()
		if err != nil {
			t.Fatalf("ListStatuses: %v", err)
		}
		if len(statuses) != 6 {
			t.Fatalf("expected 6 seeded statuses, got %d", len(statuses))
		}
	})

	t.Run("create status", func(t *testing.T) {
		s, err := store.CreateStatus("Ghosted", "#888888")
		if err != nil {
			t.Fatalf("CreateStatus: %v", err)
		}
		if s.ID == 0 {
			t.Fatal("expected non-zero ID")
		}
		if s.Name != "Ghosted" {
			t.Errorf("expected Name=Ghosted, got %q", s.Name)
		}
	})

	t.Run("update status", func(t *testing.T) {
		statuses, _ := store.ListStatuses()
		last := statuses[len(statuses)-1]
		err := store.UpdateStatus(last.ID, "Updated", "")
		if err != nil {
			t.Fatalf("UpdateStatus: %v", err)
		}
		statuses, _ = store.ListStatuses()
		found := false
		for _, s := range statuses {
			if s.ID == last.ID && s.Name == "Updated" {
				found = true
			}
		}
		if !found {
			t.Error("updated status not found")
		}
	})

	t.Run("delete status", func(t *testing.T) {
		statuses, _ := store.ListStatuses()
		before := len(statuses)
		if err := store.DeleteStatus(statuses[len(statuses)-1].ID); err != nil {
			t.Fatalf("DeleteStatus: %v", err)
		}
		statuses, _ = store.ListStatuses()
		if len(statuses) != before-1 {
			t.Errorf("expected %d statuses, got %d", before-1, len(statuses))
		}
	})
}

func TestCustomFieldCRUD(t *testing.T) {
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	statuses, _ := store.ListStatuses()

	t.Run("create and list fields", func(t *testing.T) {
		cf, err := store.CreateCustomField("Salary")
		if err != nil {
			t.Fatalf("CreateCustomField: %v", err)
		}
		if cf.ID == 0 {
			t.Fatal("expected non-zero ID")
		}
		fields, err := store.ListCustomFields()
		if err != nil {
			t.Fatalf("ListCustomFields: %v", err)
		}
		if len(fields) != 1 || fields[0].Name != "Salary" {
			t.Errorf("unexpected fields: %+v", fields)
		}
	})

	t.Run("set and get field values", func(t *testing.T) {
		fields, _ := store.ListCustomFields()
		app, _ := store.CreateApplication(db.CreateApplicationInput{
			Company:     "TestCo",
			Role:        "Dev",
			StatusID:    statuses[0].ID,
			DateApplied: "2026-06-01",
		})

		err := store.SetFieldValue(app.ID, fields[0].ID, "$120k")
		if err != nil {
			t.Fatalf("SetFieldValue: %v", err)
		}

		vals, err := store.GetFieldValues(app.ID)
		if err != nil {
			t.Fatalf("GetFieldValues: %v", err)
		}
		if len(vals) != 1 || vals[0].Value != "$120k" {
			t.Errorf("unexpected field values: %+v", vals)
		}
	})

	t.Run("delete custom field removes values", func(t *testing.T) {
		fields, _ := store.ListCustomFields()
		if err := store.DeleteCustomField(fields[0].ID); err != nil {
			t.Fatalf("DeleteCustomField: %v", err)
		}
		fields, _ = store.ListCustomFields()
		if len(fields) != 0 {
			t.Errorf("expected 0 fields, got %d", len(fields))
		}
	})
}
