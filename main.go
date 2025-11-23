package main

import (
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func main() {
	app := pocketbase.New()

	// Register custom routes and hooks
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		// Register UB authentication route
		e.Router.POST("/api/collections/users/auth-with-ub", handleUBAuth(app))
		return e.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
