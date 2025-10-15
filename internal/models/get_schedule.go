package models

//go:generate easytags $GOFILE
//go:generate easyjson -all $GOFILE
type GetScheduleRequest struct {
	Week      int    `json:"week"`
	GroupName string `json:"groupName"`
}
