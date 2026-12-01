package static

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed all:embedded
var distFS embed.FS

// Register serves the built Vue SPA as a fallback for any route not
// matched by the API. In dev this only holds a placeholder — Vite's
// dev server serves the real app on :5173. The "pro" image overwrites
// static/embedded with the real `vite build` output before compiling.
func Register(router *gin.Engine) {
	sub, err := fs.Sub(distFS, "embedded")
	if err != nil {
		panic("static: embedded assets not found: " + err.Error())
	}

	fileServer := http.FileServer(http.FS(sub))

	router.NoRoute(func(c *gin.Context) {
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path != "" {
			if f, err := sub.Open(path); err == nil {
				f.Close()
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		c.FileFromFS("index.html", http.FS(sub))
	})
}
