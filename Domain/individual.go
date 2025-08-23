package domain

// Individual represents a person's complete data model in the database.
type Individual struct {
	ID                 string   `json:"id" bson:"_id"`
	Email              string   `json:"email" bson:"email"`
	PasswordHash       string   `json:"-" bson:"password"` // Hidden from JSON
	FirstName          string   `json:"firstName" bson:"firstName"`
	LastName           string   `json:"lastName" bson:"lastName"`
	MiddleName         string   `json:"middleName" bson:"middleName"`
	Telephone          string   `json:"telephone" bson:"telephone"`
	Address            string   `json:"address" bson:"address"`
	AccountType        string   `json:"accountType" bson:"accountType"` // e.g., "individual", "admin", "organizationOwner"
	IsVerified         bool     `json:"isVerified" bson:"isVerified"`
	ProfileImage       string   `json:"profileImage" bson:"profileImage"`
	Signature          string   `json:"signature" bson:"signature"`
	VerificationImages []string `json:"verificationImages,omitempty" bson:"verificationImages,omitempty"`
}

// CreateIndividualDTO is for receiving data when creating a new user.
// It excludes system-generated fields like ID and isVerified.
type CreateIndividualDTO struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	MiddleName  string `json:"middleName"`
	Telephone   string `json:"telephone"`
	VerificationImages []string `json:"verificationImages,omitempty"`
	AccountType string `json:"accountType"` // The client provides this
}


