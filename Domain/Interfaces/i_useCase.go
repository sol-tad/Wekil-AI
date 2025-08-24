package domain

import domain "wekil_ai/Domain"

type IUserUseCase interface {
	ReSendAccessToken(jwtToken string) (string, error) // (accessTokenString, error)
	ValidOTPRequest(emailOtp *domain.EmailOTP) (*domain.UnverifiedUserDTO, error)
	StoreUserInOTPColl(user *domain.UnverifiedUserDTO) (*domain.UnverifiedUserDTO, error)
	StoreOrgInOTPColl(owner *domain.UnverifiedUserDTO, org *domain.Organization) (*domain.Organization, error)
	StoreUserOrgInOTPColl(user *domain.UnverifiedUserDTO, org *domain.Organization) (*domain.UnverifiedUserDTO, *domain.Organization, error)
	StoreUserOrgInMainColl(user *domain.UnverifiedUserDTO) (*domain.Individual, *domain.Organization, error) //! don't forget to handle the org registration in this method as well
	StoreUserInMainColl(user *domain.UnverifiedUserDTO) (*domain.Individual, error)
	StoreOrgInMainColl(owner *domain.Individual, org *domain.Organization) (*domain.Organization, error)
}
