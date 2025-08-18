package dbx

import "testing"

func TestOpenSQLiteMemory(t *testing.T) {
	db, err := Open(Options{Driver: "sqlite", DSN: ":memory:"})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if db == nil {
		t.Fatalf("db nil")
	}
}
