package palmpay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)


func SendRequest(url string, body interface{}) (*http.Response, error) {
	appId := os.Getenv("PALMPAY_APP_ID")
	countryCode := CountryNigeria
	signature, err := GenerateSignature(body)
	if err != nil {
		log.Println("Error generating signature: ", err.Error())
	}

	payloadBytes, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		"https://open-gw-daily.palmpay-inc.com/api/v2"+url,
		bytes.NewReader(payloadBytes),
	)

	if err != nil {
		log.Println(err)
	}

	req.Header.Set("CountryCode", countryCode)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", appId))
	req.Header.Set("Signature", signature)

	client := &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2: false,
		},
	}
	return client.Do(req)
}
