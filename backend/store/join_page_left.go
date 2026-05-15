package store

import "backend/models/joinPage"

var JoinPageLeftData = joinpage.JoinPageLeft{
	BrandName:            "WIP",
	SubPriceInfoHeader:   "Subscribe to WIP Pro Membership",
	MainPrice:            "$29.00",
	MainPricePeriod:      "per month",
	PricingAnnualLine:    "US$29.00",
	PricingAnnualSubline: "US$16.58 / month billed annually",
	ProDealTitle:         "WIP Pro Membership",
	ProDealPrice:         "US$29.00",
	ProDealBilled:        "Billed monthly",
	SaveDeal:             "Save $149",
	DealBenefitHint:      "with annual billing",
	DealBenefitRight:     "$16.58/month",
	SubTotalLabel:        "Subtotal",
	TotalDueLabel:        "Total due today",
	Billing: joinpage.JoinPageLeftBilling{
		Monthly: joinpage.JoinPageLeftMonthly{
			MainPriceHTML: "$29.00 <span>per month</span>",
			SubTotalVal:   "US$29.00",
			TotalDueVal:   "US$29.00",
		},
		Annual: joinpage.JoinPageLeftAnnual{
			MainPriceHTML:       "$199.00 <span>per year</span>",
			SubTotalVal:         "US$199.00",
			TotalDueVal:         "US$199.00",
			DiscountLineVisible: "$29.00",
		},
	},
}
