package shared

type Sidebar struct {
	Name       string `json:"name"`
	Link       string `json:"link"`
	Class      string `json:"class"`
	SvgSolid   string `json:"svgSolid"`
	SvgOutline string `json:"svgOutline"`
	Svg        string `json:"svg"`
}
