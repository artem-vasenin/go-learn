package encrypter

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"learnPurple/utils"
	"os"
)

type Encrypter struct {
	Key string
}

func NewEnc() *Encrypter {
	key := os.Getenv("ENC_KEY")
	if key == "" {
		panic("No encrypt key")
	}
	return &Encrypter{
		Key: key,
	}
}

func (th *Encrypter) Encrypt(val []byte) []byte {
	block, err := aes.NewCipher([]byte(th.Key))
	utils.RaisePanic(err)
	aesGsm, err := cipher.NewGCM(block)
	utils.RaisePanic(err)
	nonce := make([]byte, aesGsm.NonceSize())
	_, err = io.ReadFull(rand.Reader, nonce)
	utils.RaisePanic(err)
	return aesGsm.Seal(nonce, nonce, val, nil)
}

func (th *Encrypter) Decrypt(val []byte) []byte {
	block, err := aes.NewCipher([]byte(th.Key))
	utils.RaisePanic(err)
	aesGsm, err := cipher.NewGCM(block)
	utils.RaisePanic(err)
	nonceSize := aesGsm.NonceSize()
	nonce, ciphertext := val[:nonceSize], val[nonceSize:]
	plaintext, err := aesGsm.Open(nil, nonce, ciphertext, nil)
	utils.RaisePanic(err)
	return plaintext
}
