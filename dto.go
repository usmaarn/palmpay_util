package palmpay

type PalmpayResponse[T any] struct {
	RespCode string `json:"respCode,omitempty"`
	RespMsg  string `json:"respMsg,omitempty"`
	Data     T      `json:"data"`
}

type SkuDetails struct {
	SkuId      string          `json:"skuId,omitempty"`
	SkuName    string          `json:"skuName,omitempty"`
	TotalPrice int             `json:"totalPrice,omitempty"`
	Quantity   int             `json:"quantity,omitempty"`
	SkuInfo    *map[string]any `json:"skuInfo,omitempty"`
}

type GoodsDetails struct {
	GoodsId    string      `json:"goodsId,omitempty"`
	GoodsName  string      `json:"goodsName,omitempty"`
	Quantity   string      `json:"quantity,omitempty"`
	TotalPrice string      `json:"totalPrice,omitempty"`
	Skus       *SkuDetails `json:"skus,omitempty"`
}

type CustomerInfo struct {
	UserId        string `json:"userId,omitempty"`
	UserName      string `json:"userName,omitempty"`
	Phone         string `json:"phone,omitempty"`
	FirstName     string `json:"firstName,omitempty"`
	LastName      string `json:"lastName,omitempty"`
	Email         string `json:"email,omitempty"`
	Address       string `json:"address,omitempty"`
	CertificateNo string `json:"certificateNo,omitempty"`
}

type PayerInfo struct {
	BankCode    string `json:"bankCode,omitempty"`
	BankName    string `json:"bankName,omitempty"`
	AccountNo   string `json:"accountNo,omitempty"`
	AccountName string `json:"accountName,omitempty"`
}

type BaseRequest struct {
	Version     Version `json:"version,omitempty"`
	RequestTime int64   `json:"requestTime,omitempty"`
	NonceStr    string  `json:"nonceStr,omitempty"`
}

type QueryOrderStatusRequest struct {
	OrderID string `json:"orderId,omitempty"`
	OrderNo string `json:"orderNo,omitempty"`
}

type QueryOrderStatusResponse struct {
	OrderID           string      `json:"orderId"`
	OrderNo           string      `json:"orderNo"`
	MerchantID        string      `json:"merchantId"`
	Currency          Currency    `json:"currency"`
	Amount            int         `json:"amount"`
	OrderStatus       OrderStatus `json:"orderStatus"`
	Remark            string      `json:"remark"`
	ErrorMsg          string      `json:"errorMsg"`
	CreatedTime       int64       `json:"createdTime"`
	CompletedTime     int64       `json:"completedTime"`
	PayMethod         string      `json:"payMethod"`
	ProductType       string      `json:"productType"`
	PayerBankName     string      `json:"payerBankName"`
	PayerAccountName  string      `json:"payerAccountName"`
	PayerVirtualAccNo string      `json:"payerVirtualAccNo"`
}

type CheckoutRequest struct {
	BaseRequest
	OrderId         string        `json:"orderId,omitempty"`
	Title           string        `json:"title,omitempty"`
	Description     string        `json:"description,omitempty"`
	Amount          int           `json:"amount,omitempty"`
	Currency        Currency      `json:"currency,omitempty"`
	NotifyUrl       string        `json:"notifyUrl,omitempty"`
	CallbackUrl     string        `json:"callBackUrl,omitempty"`
	OrderExpireTime int           `json:"orderExpireTime,omitempty"`
	GoodsDetails    *GoodsDetails `json:"goodsDetails,omitempty"`
	CustomerInfo    *CustomerInfo `json:"customerInfo,omitempty"`
	Remark          string        `json:"remark,omitempty"`
	SplitDetail     string        `json:"splitDetail,omitempty"`
}

type PayWithWalletRequest struct {
	CheckoutRequest
	UserID       string `json:"userId,omitempty"`
	UserMobileNo string `json:"userMobileNo,omitempty"`
	OpenID       string `json:"openId,omitempty"`
	EvokeAndroid string `json:"evokeAndroid,omitempty"`
	EvokeIOS     string `json:"evokeIos,omitempty"`
}

type PayWithBankTransferRequest PayWithWalletRequest
type PayWithCardRequest CheckoutRequest

type PayWithMMORequest struct {
	CheckoutRequest
	Payer *PayerInfo `json:"payer,omitempty"`
	AccessMode string `json:"accessMode,omitempty"`
	UserID       string `json:"userId,omitempty"`
	UserMobileNo string `json:"userMobileNo,omitempty"`
}

type PayInRequest struct {
	PayWithWalletRequest
	ProductType string `json:"productType,omitempty"`
	Payer *PayerInfo `json:"payer,omitempty"`
	AccessMode string `json:"accessMode,omitempty"`
}

type PayInResponse struct {
	OrderNo      string      `json:"orderNo"`
	OrderStatus  OrderStatus `json:"orderStatus"`
	Message      string      `json:"message"`
	CheckoutUrl  string      `json:"checkoutUrl"`
	PayToken     string      `json:"payToken"`
	SdkSessionId string      `json:"sdkSessionId"`
	SdkSignKey   string      `json:"sdkSignKey"`
	Currency     Currency    `json:"currency"`
	OrderAmount  int         `json:"orderAmount"`
}

