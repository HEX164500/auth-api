package services

import (
	"auth-api/models"
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"golang.org/x/crypto/bcrypt"
)

type customTokenClaims struct {
	jwt.RegisteredClaims
	IsAdmin    bool
	TenantName string
}

func GetTokenSignedString(adminLogin bool, tenantName, username, password string) (string, error) {

	user, err := gorm.G[models.AdminUser](Gorm).
		Where(models.AdminUser{Username: username, Enabled: true}).
		First(context.TODO())

	if err != nil {
		return "", err
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", gorm.ErrRecordNotFound
	}

	tokenId, err := uuid.NewV7()

	if err != nil {
		return "", err
	}

	token := jwt.New(jwt.SigningMethodRS256)

	token.Claims = customTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-api",
			Subject:   username,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 30)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ID:        tokenId.String(),
		},
		IsAdmin:    adminLogin,
		TenantName: tenantName,
	}

	LoadJwtKeyPairFromDB(Gorm)

	return token.SignedString(jwtPrivateKey)

}
