package palmpay

type OrderStatus int
type Currency string
type CountryCode string
type Version string

const (
	PayInOrderStatusUnpaid = iota
	PayInOrderStatusPaying
	PayInOrderStatusSuccess
	PayInOrderStatusFail
	PayInOrderStatusClose
)

const (
	PaymentTypeWallet = "pay_wallet"
	PaymentTypeBankTransfer = "bank_transfer"
	PaymentTypeBankCard = "bank_card"
	PaymentTypeMMO = "mmo"
)

const (
	CountryNigeria = "NG"
	CountryGhana = "GH"
	CountryTanzania = "TZ"
	CountryKenya = "KE"
	CountrySouthAfrica = "ZA"
	CountryPakistan = "PK"
)

const (
	CurrencyNigeria = "NGN"
	CurrencyGhana = "GHS"
	CurrencyTanzania = "TZS"
	CurrencyKenya = "KES"
	CurrencySouthAfrica = "ZAF"
	CurrencyPakistan = "PKS"
)

const (
	VERSION_1 = "V1.1"
	VERSION_2 = "V2.0"
)

type CountryData struct {
	Currency Currency `json:"currency"`
	CountryCode CountryCode `json:"countryCode"`
	AreaCode string `json:"areaCode"`
}

