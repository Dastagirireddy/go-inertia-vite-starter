package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/petaki/inertia-go"

	"github.com/yourusername/myapp/internal/config"
	"github.com/yourusername/myapp/internal/middleware"
	"github.com/yourusername/myapp/internal/routes"
)

func main() {
	// Resolve port from ENV or default to 8080
	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Build the backend base URL so Inertia stays in sync with the port
	baseURL := "http://localhost:" + port

	// Load asset manifest (JS/CSS) once, record dev flag
	js, css, dev := config.LoadAssets()

	// Initialise Gin
	r := gin.Default()
	
	secret := "nuboxi-secret-key-12345"
	if s := os.Getenv("SECRET"); s != "" {
		secret = s
	}

	// ---- Session store ----
	store := cookie.NewStore([]byte(secret))
	r.Use(sessions.Sessions("mysession", store))

	// ---- Inertia setup ----
	inertia := inertia.New(
		baseURL,        // backend URL
		"./app.gohtml", // layout file
		"",
	)
	inertia.ShareViewData("js", js)
	inertia.ShareViewData("css", css)
	inertia.ShareViewData("isDev", dev)

	// ---- Static assets (Vite build output) ----
	r.Static("/assets", "./frontend/dist/assets")

	// ---- Share logged‑in user on every request ----
	r.Use(middleware.UserShare(inertia))

	// ---- Register API/front‑end routes ----
	routes.Register(r, inertia)

	// ---- 404 fallback ----
	r.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "404 page not found")
	})

	// ---- Start server ----
	log.Printf("✅ Server running at http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
