package routes

import (
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/petaki/inertia-go"

	"github.com/yourusername/myapp/internal/middleware"
	"github.com/yourusername/myapp/internal/services"
)

// Register sets up all HTTP handlers for the application.
func Register(r *gin.Engine, inertia *inertia.Inertia) {
	// ---------- PUBLIC ----------
	r.GET("/login", getLogin(inertia))
	r.POST("/login", postLogin(inertia))
	r.POST("/logout", postLogout)

	// ---------- AUTHENTICATED ----------
	auth := r.Group("/")
	auth.Use(middleware.RequireAuth())
	{
		auth.GET("/", getHome(inertia))
		auth.GET("/devices", getDevices(inertia))
		auth.GET("/device-paths", getDevicePaths(inertia))
		auth.GET("/device-serial-numbers", getDeviceSerialNumbers(inertia))
	}
}

// ---------- HELPERS ----------
func getPage(view, title string) gin.HandlerFunc {
	return func(c *gin.Context) {
		inertia.Render(c.Writer, c.Request, view, map[string]interface{}{
			"title": title,
		})
	}
}

// ---------- HANDLERS ----------
func getLogin(inertia *inertia.Inertia) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if session.Get("user") != nil {
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		inertia.Render(c.Writer, c.Request, "Login", map[string]interface{}{
			"title": "Login",
		})
	}
}

func postLogin(inertia *inertia.Inertia) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			Email    string `form:"email"`
			Password string `form:"password"`
		}
		if err := c.ShouldBind(&payload); err != nil {
			log.Println("Bind error:", err)
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		user, ok := services.Authenticate(payload.Email, payload.Password)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		session := sessions.Default(c)
		session.Set("user", user)
		session.Save()
		c.Redirect(http.StatusSeeOther, "/")
	}
}

func postLogout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusSeeOther, "/login")
}

func getHome(inertia *inertia.Inertia) gin.HandlerFunc { return getPage("Home", "Admin Dashboard") }
func getDevices(inertia *inertia.Inertia) gin.HandlerFunc { return getPage("Devices", "Devices") }
func getDevicePaths(inertia *inertia.Inertia) gin.HandlerFunc { return getPage("DevicePaths", "Device Paths") }
func getDeviceSerialNumbers(inertia *inertia.Inertia) gin.HandlerFunc { return getPage("DeviceSerialNumbers", "Device Serial Numbers") }
