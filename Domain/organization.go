package domain

// Organization represents an organization's complete data model.
type Organization struct {
	ID                 string `json:"id" bson:"_id"`
	OwnerID            string `json:"owner_id" bson:"owner_id"`
	OrganizationName   string `json:"organizationName" bson:"organizationName"`
	VerificationImages string `json:"verificationImage" bson:"verificationImage"`
}

type CreateOwnerDTO struct {
	Email              string   `json:"email"`
	Password           string   `json:"password"`
	FirstName          string   `json:"firstName"`
	LastName           string   `json:"lastName"`
	MiddleName         string   `json:"middleName"`
	Telephone          string   `json:"telephone"`
	AccountType        string   `json:"accountType"` // The client provides this
}
