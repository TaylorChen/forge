package dao

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/gen/common"
	_ "github.com/go-sql-driver/mysql"
)

type mysqlColumn struct {
	Name     string
	DataType string
	IsNull   string
	Key      string
}

// GenerateMySQL reads INFORMATION_SCHEMA and generates entity/dao for a table.
func GenerateMySQL(dsn, table, outDir, modelDir string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	schema := extractSchemaFromMySQLDSN(dsn)
	if schema == "" {
		return fmt.Errorf("cannot infer schema from DSN; ensure DSN ends with /<dbname>")
	}

	rows, err := db.Query(`SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_KEY
        FROM INFORMATION_SCHEMA.COLUMNS
        WHERE TABLE_SCHEMA=? AND TABLE_NAME=? ORDER BY ORDINAL_POSITION`, schema, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	var cols []mysqlColumn
	for rows.Next() {
		var c mysqlColumn
		if err := rows.Scan(&c.Name, &c.DataType, &c.IsNull, &c.Key); err != nil {
			return err
		}
		cols = append(cols, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	modelName := common.ToCamel(table)
	if modelDir == "" {
		modelDir = filepath.Join("internal", "model", "entity")
	}
	if outDir == "" {
		outDir = filepath.Join("internal", "dao")
	}
	if err := os.MkdirAll(modelDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// entity
	var ef strings.Builder
	ef.WriteString("package entity\n\n")
	ef.WriteString("type " + modelName + " struct {\n")
	for _, c := range cols {
		goType := mysqlToGo(c.DataType)
		field := common.ToCamel(c.Name)
		tag := fmt.Sprintf("`gorm:\"%s\" json:\"%s\"`", buildMySQLGormTag(c), c.Name)
		ef.WriteString(fmt.Sprintf("\t%s %s %s\n", field, goType, tag))
	}
	ef.WriteString("}\n")
	if err := os.WriteFile(filepath.Join(modelDir, strings.ToLower(modelName)+".go"), []byte(ef.String()), 0o644); err != nil {
		return err
	}

	// dao
	var df strings.Builder
	df.WriteString("package dao\n\n")
	df.WriteString("import (\n\t\"context\"\n\t\"gorm.io/gorm\"\n\tentity \"" + modulePathOr("internal/model/entity") + "\"\n)\n\n")
	df.WriteString("type " + modelName + "DAO struct{ db *gorm.DB }\n\n")
	df.WriteString("func New" + modelName + "DAO(db *gorm.DB) *" + modelName + "DAO { return &" + modelName + "DAO{db: db} }\n\n")
	df.WriteString("func (d *" + modelName + "DAO) Create(ctx context.Context, m *entity." + modelName + ") error { return d.db.WithContext(ctx).Create(m).Error }\n")
	df.WriteString("func (d *" + modelName + "DAO) GetByID(ctx context.Context, id uint) (*entity." + modelName + ", error) { var m entity." + modelName + "; if err := d.db.WithContext(ctx).First(&m, id).Error; err != nil { return nil, err }; return &m, nil }\n")
	df.WriteString("func (d *" + modelName + "DAO) Update(ctx context.Context, m *entity." + modelName + ") error { return d.db.WithContext(ctx).Save(m).Error }\n")
	df.WriteString("func (d *" + modelName + "DAO) Delete(ctx context.Context, id uint) error { return d.db.WithContext(ctx).Delete(&entity." + modelName + "{}, id).Error }\n")
	df.WriteString("func (d *" + modelName + "DAO) List(ctx context.Context, offset, limit int) ([]*entity." + modelName + ", int64, error) { var items []*entity." + modelName + "; var cnt int64; tx := d.db.WithContext(ctx).Model(&entity." + modelName + "{}); tx.Count(&cnt); if err := tx.Offset(offset).Limit(limit).Find(&items).Error; err != nil { return nil, 0, err }; return items, cnt, nil }\n")
	if err := os.WriteFile(filepath.Join(outDir, strings.ToLower(modelName)+"_dao.go"), []byte(df.String()), 0o644); err != nil {
		return err
	}

	return nil
}

func extractSchemaFromMySQLDSN(dsn string) string {
	// typical: user:pass@tcp(host:port)/dbname?params
	// find part after last '/' and before '?'
	slash := strings.LastIndex(dsn, "/")
	if slash < 0 || slash == len(dsn)-1 {
		return ""
	}
	rest := dsn[slash+1:]
	if i := strings.Index(rest, "?"); i >= 0 {
		rest = rest[:i]
	}
	// URL decode in case of escapes
	if decoded, err := url.QueryUnescape(rest); err == nil {
		rest = decoded
	}
	return rest
}

func mysqlToGo(dt string) string {
	s := strings.ToLower(dt)
	switch {
	case strings.Contains(s, "int"):
		return "uint"
	case strings.Contains(s, "char") || strings.Contains(s, "text") || strings.Contains(s, "json"):
		return "string"
	case strings.Contains(s, "decimal") || strings.Contains(s, "numeric") || strings.Contains(s, "float") || strings.Contains(s, "double"):
		return "float64"
	case strings.Contains(s, "bool"):
		return "bool"
	case strings.Contains(s, "time") || strings.Contains(s, "date"):
		return "time.Time"
	default:
		return "string"
	}
}

func buildMySQLGormTag(c mysqlColumn) string {
	parts := []string{}
	if c.Key == "PRI" {
		parts = append(parts, "primaryKey")
	}
	if c.IsNull == "NO" {
		parts = append(parts, "not null")
	}
	return strings.Join(parts, ";")
}
