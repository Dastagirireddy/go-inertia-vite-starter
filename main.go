package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/petaki/inertia-go"
)

type Manifest map[string]struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
}

var (
	entryJS  string
	entryCSS string
	isDev    bool
)

func loadAssets() (js string, css string, isDev bool) {
	log.Print("APP_ENV = " + os.Getenv("APP_ENV"))
	if os.Getenv("APP_ENV") == "dev" {
		return "http://localhost:5173/src/main.jsx", "", true
	}

	data, err := os.ReadFile("./frontend/dist/.vite/manifest.json")
	if err != nil {
		log.Fatal(err)
	}

	var manifest Manifest
	json.Unmarshal(data, &manifest)

	entry := manifest["index.html"]

	js = "/" + entry.File
	if len(entry.CSS) > 0 {
		css = "/" + entry.CSS[0]
	}
	return js, css, false
}

func main() {
	entryJS, entryCSS, isDev = loadAssets()

	r := gin.Default()

	inertiaManager := inertia.New(
		"http://localhost:8080",
		"./app.gohtml",
		"",
	)
	
	log.Println(entryJS)
	log.Println(entryCSS)
	log.Println(isDev)

	// 🔴 THIS IS REQUIRED
	inertiaManager.ShareViewData("js", entryJS)
	inertiaManager.ShareViewData("css", entryCSS)
	inertiaManager.ShareViewData("isDev", isDev)

	// Static assets
	r.Static("/assets", "./frontend/dist/assets")

	r.GET("/", func(c *gin.Context) {
		err := inertiaManager.Render(
			c.Writer,
			c.Request,
			"Home",
			map[string]interface{}{
				"title": "Gin + Inertia + Vite",
			},
		)
		if err != nil {
			log.Println(err)
		}
	})

	r.GET("/about", func(c *gin.Context) {
		inertiaManager.Render(
			c.Writer,
			c.Request,
			"About",
			map[string]interface{}{
				"title": "About Page",
			},
		)
	})

	log.Println("http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
