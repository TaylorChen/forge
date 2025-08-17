package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/gen/common"
)

// Generate creates a service skeleton for given model name.
// modelName: PascalCase model entity name, e.g., User
// daoPkg: import path to dao package, e.g., <module>/internal/dao
// outDir: output directory for service files; if empty, internal/service/<lower>
func Generate(modelName, daoPkg, outDir string) error {
	if modelName == "" {
		return fmt.Errorf("empty model name")
	}
	lower := strings.ToLower(modelName)
	if outDir == "" {
		outDir = filepath.Join("internal", "service", lower)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	module := daoPkg
	if module == "" {
		if m, err := common.ReadModulePath(); err == nil && m != "" {
			module = filepath.Join(m, "internal", "dao")
		} else {
			module = "internal/dao"
		}
	}
	entityPath := modulePathJoin("internal/model/entity")

	content := fmt.Sprintf(`package %s

import (
	"context"
	dao "%s"
	entity "%s"
)

type Service struct { dao *dao.%sDAO }

func NewService(d *dao.%sDAO) *Service { return &Service{dao: d} }

func (s *Service) Create(m *entity.%s) error { return s.dao.Create(context.Background(), m) }
func (s *Service) GetByID(id uint) (*entity.%s, error) { return s.dao.GetByID(context.Background(), id) }
func (s *Service) Update(m *entity.%s) error { return s.dao.Update(context.Background(), m) }
func (s *Service) Delete(id uint) error { return s.dao.Delete(context.Background(), id) }
func (s *Service) List(offset, limit int) ([]*entity.%s, int64, error) { return s.dao.List(context.Background(), offset, limit) }
`, lower, module, entityPath, modelName, modelName, modelName, modelName, modelName, modelName)

	return os.WriteFile(filepath.Join(outDir, "service.go"), []byte(content), 0o644)
}

func modulePathJoin(rel string) string {
	if m, err := common.ReadModulePath(); err == nil && m != "" {
		return filepath.Join(m, rel)
	}
	return rel
}
