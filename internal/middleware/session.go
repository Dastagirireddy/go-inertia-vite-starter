package middleware

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/petaki/inertia-go"
)

// UserShare attaches the currently authenticated user (or nil) to every
// Inertia page.  It is useful for keeping the auth object in the front‑end
// state without passing it explicitly from each handler.
func UserShare(inertia *inertia.Inertia) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if u := session.Get("user"); u != nil {
			inertia.Share("auth", map[string]interface{}{"user": u})
		} else {
			inertia.Share("auth", nil)
		}
		c.Next()
	}
}
