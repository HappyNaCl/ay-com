package factory

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"github.com/google/uuid"
)

type PremiumRequestFactory struct { }

func NewPremiumRequestFactory() *PremiumRequestFactory {
	return &PremiumRequestFactory{}
}

func (f *PremiumRequestFactory) CreatePremiumRequest(userId uuid.UUID, reason, photoUrl, identityCardNumber string) (*model.PremiumRequest, error) {
	key := os.Getenv("ENCRYPT_KEY")
	
	c, err := aes.NewCipher([]byte(key))
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(c)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	encryptedIdentityCard := gcm.Seal(nonce, nonce, []byte(identityCardNumber), nil)

	return &model.PremiumRequest{
		Id: uuid.New(),
		UserId: userId,
		Reason: reason,
		PhotoUrl: photoUrl,
		IdentityCardNumber: base64.StdEncoding.EncodeToString(encryptedIdentityCard),
	}, nil
}