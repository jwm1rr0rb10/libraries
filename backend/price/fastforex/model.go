package fastforex

const SystemName = "fastforex-price"

type fetchResponse struct {
	Base    string `json:"base"`
	Result  map[string]float64
	Updated string `json:"updated"`
	Ms      int    `json:"ms"`
}
