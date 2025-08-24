package usecases

import (
	"context"
	"fmt"
	"time"
	converter "wekil_ai/Delivery/Converter"
	domain "wekil_ai/Domain"
	domainInterface "wekil_ai/Domain/Interfaces"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserUseCase struct {
	userDataBase    domain.IIndividualRepository
	orgDataBase     domain.IOrganizationRepository
	userOTPDataBase domainInterface.IOTPRepository
	orgOTPDataBase  domainInterface.IOTPRepositoryOrg
	auth            domainInterface.IAuthentication
}

// StoreUserOrgInOTPColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreUserOrgInOTPColl(user *domain.UnverifiedUserDTO, org *domain.Organization) (*domain.UnverifiedUserDTO, *domain.Organization, error) {
	unvUser, err := u.StoreUserInOTPColl(user)
	if err != nil {
		return nil, nil, err
	}
	if org != nil {
		orgRes, err := u.StoreOrgInOTPColl(unvUser, org)
		if err != nil {
			return unvUser, nil, err
		}
		return unvUser, orgRes, nil
	}
	return unvUser, nil, nil
}

// StoerUserOrgInMainColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreUserOrgInMainColl(user *domain.UnverifiedUserDTO) (*domain.Individual, *domain.Organization, error) {
	userOTPID := user.ID
	userResult, err := u.StoreUserInMainColl(user)
	if err != nil {
		return nil, nil, err
	}
	if userResult.AccountType == domain.OrganizationOwnerRole {
		orgInOtp, err := u.orgOTPDataBase.GetByOwnerID(context.Background(), userOTPID.Hex())
		if err != nil {
			return nil, nil, fmt.Errorf("can't find the organization user registered with ⚠️")
		}
		orgResult, err := u.StoreOrgInMainColl(userResult, orgInOtp)
		if err != nil {
			return userResult, nil, err
		}
		return userResult, orgResult, nil
	}
	return userResult, nil, nil
}

// StoreOrgInMainColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreOrgInMainColl(owner *domain.Individual, org *domain.Organization) (*domain.Organization, error) {
	// the organization info should be edited here
	org.CreatedAt = time.Now()
	org.UpdatedAt = time.Now()
	org.OwnerID = owner.ID
	return u.orgDataBase.CreateOrganization(context.Background(), org)
}

// StoreOrgInOTPColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreOrgInOTPColl(owner *domain.UnverifiedUserDTO, org *domain.Organization) (*domain.Organization, error) {
	org.OwnerID = owner.ID
	return u.orgOTPDataBase.StoreOrgInfo(context.Background(), org)

}

// StoreUserInMainColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreUserInMainColl(user *domain.UnverifiedUserDTO) (*domain.Individual, error) {
	ind := converter.ToIndividual(user)
	ind.ID = primitive.NilObjectID // making it intentionaly not to store the id of OTP DB in the main
	return u.userDataBase.CreateIndividual(context.Background(), ind)

}

// StoreUserInOTPColl implements domain.IUserUseCase.
func (u *UserUseCase) StoreUserInOTPColl(user *domain.UnverifiedUserDTO) (*domain.UnverifiedUserDTO, error) {
	return u.userOTPDataBase.StoreOTP(context.Background(), user)
}

// ValidOTPRequest implements domain.IUserUseCase.
func (u *UserUseCase) ValidOTPRequest(emailOtp *domain.EmailOTP) (*domain.UnverifiedUserDTO, error) {
	user, err := u.userOTPDataBase.GetByEmail(context.Background(), emailOtp.Email)
	if err != nil {
		return nil, err
	}
	if user.OTP != emailOtp.OTP {
		return nil, fmt.Errorf("incorrect OTP")
	}
	// if the otp is a match it should be deleted from the otp db
	u.userOTPDataBase.DeleteByID(context.Background(), user.ID.Hex()) // it shouldn't return an error because of this
	return user, err
}

// ReSendAccessToken implements domain.IUserUseCase.
func (u *UserUseCase) ReSendAccessToken(jwtToken string) (string, error) {
	userClaim, err := u.auth.ParseTokenToClaim(jwtToken)
	if err != nil {
		return "", err
	}
	// if the tokentype isn't refreshToken then it is invalid token type
	if userClaim.TokenType != domainInterface.RefreshToken {
		return "", fmt.Errorf("invalid token type")
	}
	//? Even thoug the current User claim has the tokenType == refreshToken inside genereateToken it will be changed
	accessTokenString, err := u.auth.GenerateToken(userClaim, domainInterface.AccessToken)
	if err != nil {
		return "", err
	}
	return accessTokenString, nil
}

func NewUserUseCase(AUTH domainInterface.IAuthentication) domainInterface.IUserUseCase {
	return &UserUseCase{
		auth: AUTH,
	}
}
