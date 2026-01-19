package palmpay

import (
	"encoding/json"
	"io"

	"github.com/jinzhu/copier"
)

func Checkout(request CheckoutRequest) (PalmpayResponse[PayInResponse], error) {
	var payload PayInRequest
	var response PalmpayResponse[PayInResponse]

	err := copier.Copy(&payload, &request)
	if err != nil {
		return response, err
	}

	resp, err := SendRequest("/payment/merchant/createorder", request)
	if err != nil {
		return response, err
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(dataBytes, &response)
	return response, nil
}

func PayWithBankTransfer(request PayWithBankTransferRequest) (PalmpayResponse[PayInResponse], error) {
	var payload PayInRequest
	var response PalmpayResponse[PayInResponse]

	err := copier.Copy(&payload, &request)
	if err != nil {
		return response, err
	}

	payload.ProductType = PaymentTypeBankCard

	resp, err := SendRequest("/payment/merchant/createorder", request)
	if err != nil {
		return response, err
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(dataBytes, &response)
	return response, nil
}

func PayWithWallet(request PayWithWalletRequest) (PalmpayResponse[PayInResponse], error) {
	var payload PayInRequest
	var response PalmpayResponse[PayInResponse]

	err := copier.Copy(&payload, &request)
	if err != nil {
		return response, err
	}

	payload.ProductType = PaymentTypeWallet

	resp, err := SendRequest("/payment/merchant/createorder", request)
	if err != nil {
		return response, err
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(dataBytes, &response)
	return response, nil
}

func PayWithMMO(request PayWithMMORequest) (PalmpayResponse[PayInResponse], error) {
	var payload PayInRequest
	var response PalmpayResponse[PayInResponse]

	err := copier.Copy(&payload, &request)
	if err != nil {
		return response, err
	}

	payload.ProductType = PaymentTypeMMO

	resp, err := SendRequest("/payment/merchant/createorder", request)
	if err != nil {
		return response, err
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(dataBytes, &response)
	return response, nil
}
