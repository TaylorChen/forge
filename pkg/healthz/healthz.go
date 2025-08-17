package healthz

import (
	"github.com/TaylorChen/forge/pkg/httpx"
)

func MountRouter(r httpx.Router) {
	r.GET("/healthz", func(c *httpx.Context) {
		c.JSON(200, map[string]interface{}{
			"code":    200,
			"message": "success",
			"data":    map[string]interface{}{"status": "ok"},
		})
	})
}
