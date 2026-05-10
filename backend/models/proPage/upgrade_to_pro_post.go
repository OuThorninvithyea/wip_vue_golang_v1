package propage

type UpgradeToProPost struct {
	Title          string                    `json:"title"`
	UpgradeHeading string                    `json:"upgradeHeading"`
	Features       []UpgradeToProPostFeature `json:"features"`
}

type UpgradeToProPostFeature struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
