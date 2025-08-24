package usecases

import (
	"fmt"
	domainInterface "wekil_ai/Domain/Interfaces"
)

type UserUseCase struct {
	// userDataBase domain.IIndividualRepository //? for the time being
	// orgDataBase domain.IOrganizationRepository //? for the time being
	auth domainInterface.IAuthentication
}

// ReSendAccessToken implements domain.IUserUseCase.
func (u *UserUseCase) ReSendAccessToken(jwtToken string) (string, error) {
	userClaim, err := u.auth.ParseTokenToClaim(jwtToken)
	if err != nil{
		return "", err
	}
	// if the tokentype isn't refreshToken then it is invalid token type
	if userClaim.TokenType != domainInterface.RefreshToken{
		return "", fmt.Errorf("invalid token type")
	}
	//? Even thoug the current User claim has the tokenType == refreshToken inside genereateToken it will be changed
	accessTokenString, err := u.auth.GenerateToken(userClaim, domainInterface.AccessToken)
	if err != nil{
		return "", err
	}
	return accessTokenString, nil
}

func NewUserUseCase(AUTH domainInterface.IAuthentication) domainInterface.IUserUseCase {
	return &UserUseCase{
		auth: AUTH,
	}
}
