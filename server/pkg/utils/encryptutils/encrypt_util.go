package encryptutils

import (
	"crypto/aes"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ProtonMail/go-crypto/eax"
	"k8s.io/klog/v2"
)

const PrefixHybrid = "HYBRID:"

func Decrypt(encodeData, privateKeyPath, tenantId string) (string, error) {

	encryptedText, err := base64.StdEncoding.DecodeString(encodeData)
	if err != nil {
		return "", err
	}
	if len(encryptedText) < len(PrefixHybrid) {
		err = errors.New("encryptedData is too short")
		klog.ErrorS(err, "Decrypt error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}

	// check prefix
	if !strings.HasPrefix(string(encryptedText), PrefixHybrid) {
		err = errors.New("encryptedData does not start with the hybrid prefix")
		klog.ErrorS(err, "Decrypt error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}

	rsaKey, err := getPrivateKey(privateKeyPath, tenantId)
	if err != nil {
		return "", err
	}

	// remove prefix
	encryptedText = encryptedText[len([]byte(PrefixHybrid)):]

	// Encrypted data has four part, encrypted ase key + nonce + tag + encrypted value
	// Length of the nonce and tag is fixed, 16
	encryptedAESKey := encryptedText[:rsaKey.Size()]
	nonce := encryptedText[rsaKey.Size() : rsaKey.Size()+16]
	tag := encryptedText[rsaKey.Size()+16 : rsaKey.Size()+32]
	ciphertext := encryptedText[rsaKey.Size()+32:]

	aesKey, err := rsa.DecryptOAEP(sha1.New(), nil, rsaKey, encryptedAESKey, nil)
	if err != nil {
		klog.ErrorS(err, "Decrypt DecryptOAEP error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		klog.ErrorS(err, "Decrypt aes.NewCipher error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}
	newCipher, err := eax.NewEAX(block)
	if err != nil {
		klog.ErrorS(err, "Decrypt eax.NewEAX error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}

	combined := append(ciphertext, tag...)
	decryptedData, err := newCipher.Open(nil, nonce, combined, nil)
	if err != nil {
		klog.ErrorS(err, "Decrypt newCipher.Open error", "encodeData", encodeData, "tenantId", tenantId)
		return "", err
	}
	return string(decryptedData), nil
}

// getPrivateKey retrieves the RSA private key and initializes the cipher.
func getPrivateKey(privateKeyPath, tenantId string) (*rsa.PrivateKey, error) {
	filePath := fmt.Sprintf(privateKeyPath, tenantId) // private.pem path
	privateKeyPem, err := os.ReadFile(filePath)
	if err != nil {
		klog.ErrorS(err, "getPrivateKey error", "key path", filePath)
		return nil, err
	}

	block, _ := pem.Decode(privateKeyPem)
	if block == nil {
		err = errors.New("failed to parse PEM block containing the key")
		klog.ErrorS(err, "getPrivateKey error", "key path", filePath)
		return nil, err
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		klog.ErrorS(err, "getPrivateKey error", "key path", filePath)
		return nil, err
	}
	return privateKey, nil
}
