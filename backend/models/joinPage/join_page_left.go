package joinpage

type JoinPageLeft struct {
	BrandName            string              `json:"brandName"`
	SubPriceInfoHeader   string              `json:"subPriceInfoHeader"`
	MainPrice            string              `json:"mainPrice"`
	MainPricePeriod      string              `json:"mainPricePeriod"`
	PricingAnnualLine    string              `json:"pricingAnnualLine"`
	PricingAnnualSubline string              `json:"pricingAnnualSubline"`
	ProDealTitle         string              `json:"proDealTitle"`
	ProDealPrice         string              `json:"proDealPrice"`
	ProDealBilled        string              `json:"proDealBilled"`
	SaveDeal             string              `json:"saveDeal"`
	DealBenefitHint      string              `json:"dealBenefitHint"`
	DealBenefitRight     string              `json:"dealBenefitRight"`
	SubTotalLabel        string              `json:"subTotalLabel"`
	TotalDueLabel        string              `json:"totalDueLabel"`
	Billing              JoinPageLeftBilling `json:"billing"`
}

type JoinPageLeftBilling struct {
	Monthly JoinPageLeftMonthly `json:"monthly"`
	Annual  JoinPageLeftAnnual  `json:"annual"`
}

type JoinPageLeftMonthly struct {
	MainPriceHTML string `json:"mainPriceHtml"`
	SubTotalVal   string `json:"subTotalVal"`
	TotalDueVal   string `json:"totalDueVal"`
}

type JoinPageLeftAnnual struct {
	MainPriceHTML       string `json:"mainPriceHtml"`
	SubTotalVal         string `json:"subTotalVal"`
	TotalDueVal         string `json:"totalDueVal"`
	DiscountLineVisible string `json:"discountLineVisible"`
}
