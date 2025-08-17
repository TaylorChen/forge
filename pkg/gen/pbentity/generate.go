package pbentity

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

// Generate emits a basic proto file describing a table with columns as string fields.
func Generate(driver, dsn, table, outDir, pkg, filename string) error {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	cols := []struct{ Name, Typ string }{}
	switch driver {
	case "sqlite", "sqlite3":
		rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
		if err != nil {
			return err
		}
		defer rows.Close()
		var cid int
		var name, ctype, notnull, dflt, pk interface{}
		for rows.Next() {
			_ = rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk)
			cols = append(cols, struct{ Name, Typ string }{fmt.Sprint(name), fmt.Sprint(ctype)})
		}
	case "mysql":
		rows, err := db.Query(`SELECT COLUMN_NAME, DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, table)
		if err != nil {
			return err
		}
		defer rows.Close()
		var name, typ string
		for rows.Next() {
			_ = rows.Scan(&name, &typ)
			cols = append(cols, struct{ Name, Typ string }{name, typ})
		}
	default:
		return fmt.Errorf("unsupported driver: %s", driver)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("syntax = \"proto3\";\npackage " + pkg + ";\nmessage " + table + " {\n")
	for i, c := range cols {
		fmt.Fprintf(&b, "  string %s = %d;\n", c.Name, i+1)
	}
	b.WriteString("}\n")
	return os.WriteFile(filepath.Join(outDir, filename), []byte(b.String()), 0o644)
}
