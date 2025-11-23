package main

import (
	"net/http"

	ub "github.com/ahmdyaasiin/ub-auth-without-notification/v3"
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"
)

type ubAuthRequest struct {
	Identity string `json:"identity"` // Email or NIM
	Password string `json:"password"`
}

type ubAuthResponse struct {
	Token  string                 `json:"token"`
	Record map[string]interface{} `json:"record"`
}

func handleUBAuth(app *pocketbase.PocketBase) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		// Parse request body
		data := &ubAuthRequest{}
		if err := e.BindBody(data); err != nil {
			return e.BadRequestError("Invalid request body", err)
		}

		// Validate UB credentials
		ubUser, err := ub.Auth(data.Identity, data.Password)
		if err != nil {
			return e.BadRequestError("Invalid UB credentials", err)
		}

		// Get or create user in PocketBase
		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return e.InternalServerError("Failed to find users collection", err)
		}

		// Try to find existing user by NIM or email
		var record *core.Record
		record, _ = app.FindFirstRecordByFilter(
			usersCollection.Id,
			"nim = {:nim} || email = {:email}",
			dbx.Params{
				"nim":   ubUser.NIM,
				"email": ubUser.Email,
			},
		)

		if record == nil {
			// Create new user
			record = core.NewRecord(usersCollection)
			record.Set("email", ubUser.Email)
			record.Set("emailVisibility", true)
			record.Set("verified", true)
			
			// Generate a random password (user won't use it, only UB auth)
			randomPassword := security.RandomString(32)
			record.Set("password", randomPassword)
			record.Set("passwordConfirm", randomPassword)
		}

		// Update user data from UB
		record.Set("nim", ubUser.NIM)
		record.Set("name", ubUser.FullName)
		record.Set("username", ubUser.NIM) // Use NIM as username
		
		// Save user record
		if err := app.Save(record); err != nil {
			return e.InternalServerError("Failed to save user", err)
		}

		// Generate auth token
		token, err := record.NewAuthToken()
		if err != nil {
			return e.InternalServerError("Failed to generate token", err)
		}

		// Return response
		return e.JSON(http.StatusOK, ubAuthResponse{
			Token:  token,
			Record: record.PublicExport(),
		})
	}
}
