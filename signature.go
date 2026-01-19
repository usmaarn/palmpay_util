package palmpay

import (
	"bytes"
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

func GetPrivateKey() (*rsa.PrivateKey, error) {
	privateKeyEnv := os.Getenv("PALMPAY_PRIVATE_KEY")
	if privateKeyEnv == "" {
		return nil, errors.New("Unable to load PALMPAY_PRIVATE_KEY from env")
	}
	privateKeyEnv = "-----BEGIN PRIVATE KEY-----\n" + privateKeyEnv + "\n-----END PRIVATE KEY-----"

	block, _ := pem.Decode([]byte(privateKeyEnv))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		return key, err
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return parsedKey.(*rsa.PrivateKey), nil
}

func ConvertStructToMap(data any) (map[string]any, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	var dataMap map[string]any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	err = dec.Decode(&dataMap)
	// err = json.Unmarshal(b, &dataMap)
	if err != nil {
		return nil, err
	}
	return dataMap, nil
}

func MapToSortedString(data map[string]any) string {
	arrKeys := []string{}
	for key, _ := range data {
		arrKeys = append(arrKeys, key)
	}
	slices.Sort(arrKeys)

	arrKeyValues := []string{}

	for _, key := range arrKeys {
		arrKeyValues = append(arrKeyValues, fmt.Sprintf("%s=%v", key, data[key]))
	}
	return strings.Join(arrKeyValues, "&")
}

func GenerateSignature(data any) (string, error) {
	dataMap, err := ConvertStructToMap(data)
	if err != nil {
		panic(err)
	}

	sortedString := MapToSortedString(dataMap)

	//Generate MD5 Hash
	hash := md5.Sum([]byte(sortedString))
	md5String := fmt.Sprintf("%X", hash)
	fmt.Println("MD5 String: ", md5String)

	//Load Private Key

	//Sign Payload
	key, err := GetPrivateKey()
	if err != nil {
		return "", err
	}

	sign := sha1.New()
	sign.Write([]byte(md5String))
	signed := sign.Sum(nil)

	signatureByte, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA1, signed)
	if err != nil {
		return "", err
	}

	signature := base64.StdEncoding.EncodeToString(signatureByte)
	return signature, nil
}
