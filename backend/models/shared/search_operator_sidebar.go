package shared

type SearchOperatorSidebar struct {
	Title     string           `json:"title"`
	Operators []SearchOperator `json:"operators"`
}

type SearchOperator struct {
	Operator    string `json:"operator"`
	Description string `json:"description"`
}
