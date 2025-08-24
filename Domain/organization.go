package domain

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Organization represents an organization's complete data model.
type Organization struct {
	ID                 primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	OwnerID            primitive.ObjectID `json:"owner_id" bson:"owner_id"`
	OrganizationName   string             `json:"organization_name" bson:"organization_name"`
	VerificationImages []string           `json:"verification_images,omitempty" bson:"verification_images,omitempty"`
	CreatedAt          time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at" bson:"updated_at"`
}

// IOrganizationRepository is the interface for organization-related database operations.
type IOrganizationRepository interface {
	CreateOrganization(ctx context.Context, organization *Organization) (*Organization, error)
	FindByOwnerID(ctx context.Context, ownerID string) (*Organization, error)
	FindByID(ctx context.Context, organizationID string) (*Organization, error)
	// Example of an update method with context.
	// UpdateOrganization(ctx context.Context, organizationID primitive.ObjectID, updates map[string]interface{}) (*Organization, error) // for the time being
}

// UpdateOrganizationDTO represents the data transfer object for updating an organization's profile.
// Pointers are used to distinguish between a field being absent and a field being explicitly set to an empty value.
type UpdateOrganizationDTO struct {
	OrganizationName   *string   `json:"organization_name,omitempty"`
	VerificationImages *[]string `json:"verification_images,omitempty"`
}
