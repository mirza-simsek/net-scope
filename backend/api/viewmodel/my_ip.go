package viewmodel

import "github.com/mirza-simsek/net-scope/backend/common/model"

type MyIPResponse struct {
	Success  bool   `json:"success"`
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
}

func NewMyIPResponse(result model.MyIPResult) MyIPResponse {
	return MyIPResponse{
		Success:  true,
		IP:       result.IP,
		Hostname: result.Hostname,
	}
}
