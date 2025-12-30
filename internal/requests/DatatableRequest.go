package requests

type DatatableRequest struct {
	Draw   int `json:"draw"`
	Start  int `json:"start"`
	Length int `json:"length"`
	Search struct {
		Value string `json:"value"`
	} `json:"search"`
	Order []struct {
		Column int    `json:"column"`
		Dir    string `json:"dir"`
	} `json:"order"`
	Columns []struct {
		Data string `json:"data"`
	} `json:"columns"`
}
