package ctrl

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/gen/common"
)

// Generate a REST controller for a model using entity binding.
func Generate(name, model, servicePkg, apiPkg, outDir string) error {
	if name == "" || model == "" {
		return fmt.Errorf("name/model required")
	}
	if outDir == "" {
		outDir = filepath.Join("internal", "controller", name)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if servicePkg == "" {
		servicePkg = modulePathJoin(filepath.Join("internal", "service", strings.ToLower(model)))
	}
	entityPkg := modulePathJoin("internal/model/entity")

	content := fmt.Sprintf(`package %s

import (
	"strconv"
	entity "%s"
	svc "%s"
	"github.com/TaylorChen/forge/pkg/httpx"
)

func RegisterHTTP(r httpx.Router, s *svc.Service) {
	g := r.Group("/api/v1/%s")
	g.POST("", func(c *httpx.Context){
		var m entity.%s
		if err := c.ShouldBindJSON(&m); err != nil { c.JSON(200, map[string]any{"code":400,"message": err.Error()}); return }
		if err := s.Create(&m); err != nil { c.JSON(200, map[string]any>{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": m})
	})
	g.GET(":id", func(c *httpx.Context) {
		id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		m, err := s.GetByID(uint(id64))
		if err != nil { c.JSON(200, map[string]any>{"code":404,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": m})
	})
	g.PUT(":id", func(c *httpx.Context){
		var m entity.%s
		if err := c.ShouldBindJSON(&m); err != nil { c.JSON(200, map[string]any>{"code":400,"message": err.Error()}); return }
		if err := s.Update(&m); err != nil { c.JSON(200, map[string]any>{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success"})
	})
	g.DELETE(":id", func(c *httpx.Context){
		id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		if err := s.Delete(uint(id64)); err != nil { c.JSON(200, map[string]any>{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success"})
	})
	g.GET("", func(c *httpx.Context){
		items, total, err := s.List(0, 20)
		if err != nil { c.JSON(200, map[string]any>{"code":500,"message": err.Error()}); return }
		c.JSON(200, map[string]any{"code":200,"message":"success","data": map[string]any{"total": total, "items": items}})
	})
}
`, name, entityPkg, servicePkg, name, model, model)
	return os.WriteFile(filepath.Join(outDir, "controller.go"), []byte(content), 0o644)
}

func modulePathJoin(rel string) string {
	if m, err := common.ReadModulePath(); err == nil && m != "" {
		return filepath.Join(m, rel)
	}
	return rel
}
