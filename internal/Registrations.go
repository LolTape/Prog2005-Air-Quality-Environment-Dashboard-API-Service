package internal

import (
	"assignment2/database"
	"assignment2/structs"
	"context"
)

const Collection = "registrations"

func SaveRegistration(ctx context.Context, reg structs.Registrations) error {
	client, err := database.GetFirebaseClient()
	if err != nil {
		return err
	}

	// Store document with ID as key
	_, err = client.Collection(Collection).Doc(reg.ID).Set(ctx, reg)
	return err
}
