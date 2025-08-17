package dao

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/gen/common"
	_ "github.com/mattn/go-sqlite3"
)

type Column struct {
	Name    string
	Type    string
	NotNull bool
	PK      bool
}

func GenerateSQLite(dsn, table, outDir, modelDir string) error {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info('%s')", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	var cols []Column
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols = append(cols, Column{Name: name, Type: ctype, NotNull: notnull == 1, PK: pk == 1})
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
		goType := sqliteToGo(c.Type)
		field := common.ToCamel(c.Name)
		tag := fmt.Sprintf("`gorm:\"%s\" json:\"%s\"`", buildGormTag(c), c.Name)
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

func sqliteToGo(ctype string) string {
	s := strings.ToLower(ctype)
	switch {
	case strings.Contains(s, "int"):
		return "uint"
	case strings.Contains(s, "char") || strings.Contains(s, "text"):
		return "string"
	case strings.Contains(s, "real") || strings.Contains(s, "floa") || strings.Contains(s, "doub"):
		return "float64"
	default:
		return "string"
	}
}

func buildGormTag(c Column) string {
	parts := []string{}
	if c.PK {
		parts = append(parts, "primaryKey")
	}
	if c.NotNull {
		parts = append(parts, "not null")
	}
	return strings.Join(parts, ";")
}

func modulePathOr(fallback string) string {
	if m, err := common.ReadModulePath(); err == nil && m != "" {
		return filepath.Join(m, fallback)
	}
	return fallback
}
