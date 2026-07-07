package services

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"time"

	"gorm.io/gorm"
)

type KeyPairRecord struct {
	gorm.Model
	PrivateKeyPEM string `gorm:"type:text;not null"`
	PublicKeyPEM  string `gorm:"type:text;not null"`
}

var (
	jwtPrivateKey  *rsa.PrivateKey
	jwtPublicKey   *rsa.PublicKey
	jwtNextRefresh time.Time
)

func NewJwtSignRs256KeyPair(db *gorm.DB) error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	publicKey := &privateKey.PublicKey

	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	})

	pubBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	record := KeyPairRecord{
		PrivateKeyPEM: string(privPEM),
		PublicKeyPEM:  string(pubPEM),
	}

	if err := db.Create(&record).Error; err != nil {
		return err
	}

	jwtPrivateKey = privateKey
	jwtPublicKey = publicKey

	return nil
}

func LoadJwtKeyPairFromDB(db *gorm.DB) error {

	if jwtPrivateKey != nil && jwtPublicKey != nil {
		if time.Now().Before(jwtNextRefresh) {
			return nil
		}
	}

	var record KeyPairRecord

	if err := db.Last(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return NewJwtSignRs256KeyPair(db)
		}
		return err
	}

	blockPriv, _ := pem.Decode([]byte(record.PrivateKeyPEM))
	if blockPriv == nil || blockPriv.Type != "RSA PRIVATE KEY" {
		return errors.New("Invalid private key")
	}

	privKey, err := x509.ParsePKCS1PrivateKey(blockPriv.Bytes)
	if err != nil {
		return err
	}

	blockPub, _ := pem.Decode([]byte(record.PublicKeyPEM))
	if blockPub == nil || blockPub.Type != "PUBLIC KEY" {
		return errors.New("Invalid public key")
	}

	pubKeyInterface, err := x509.ParsePKIXPublicKey(blockPub.Bytes)
	if err != nil {
		return err
	}

	pubKey, ok := pubKeyInterface.(*rsa.PublicKey)
	if !ok {
		return errors.New("Invalid public key")
	}

	jwtPrivateKey = privKey
	jwtPublicKey = pubKey
	jwtNextRefresh = time.Now().Add(time.Minute * 5)

	return nil
}
