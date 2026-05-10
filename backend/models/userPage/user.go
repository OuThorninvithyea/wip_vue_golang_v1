package userpage

import "backend/models/shared"

type UserPage struct {
	Page                   string                  `json:"page"`
	Title                  string                  `json:"title"`
	SearchPh               string                  `json:"searchPh"`
	SearchBtn              string                  `json:"searchBtn"`
	Tabs                   []shared.UserPageTab    `json:"tabs"`
	SearchOperatorsHeading string                  `json:"searchOperatorsHeading"`
	SearchOperators        []shared.SearchOperator `json:"searchOperators"`
}
