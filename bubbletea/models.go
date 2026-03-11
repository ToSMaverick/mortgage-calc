package main

type MortgageInputs struct {
	PropertyValue        float64 `json:"property_value"`
	DownPayment          float64 `json:"down_payment"`
	LoanAmount           float64 `json:"loan_amount"`
	InterestRate         float64 `json:"interest_rate"`
	LoanTermYears        uint32  `json:"loan_term_years"`
	PropertyTaxAnnual    float64 `json:"property_tax_annual"`
	HomeInsuranceAnnual float64 `json:"home_insurance_annual"`
	PmiRate              float64 `json:"pmi_rate"`
	HoaMonthly           float64 `json:"hoa_monthly"`
}

type MortgagePayment struct {
	PrincipalInterest float64 `json:"principal_interest"`
	PropertyTax       float64 `json:"property_tax"`
	HomeInsurance     float64 `json:"home_insurance"`
	Pmi               float64 `json:"pmi"`
	Hoa               float64 `json:"hoa"`
	TotalMonthly      float64 `json:"total_monthly"`
}

type AmortizationEntry struct {
	PaymentNumber    uint32  `json:"payment_number"`
	PaymentAmount    float64 `json:"payment_amount"`
	PrincipalPayment float64 `json:"principal_payment"`
	InterestPayment  float64 `json:"interest_payment"`
	RemainingBalance float64 `json:"remaining_balance"`
}
