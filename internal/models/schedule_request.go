package models

//go:generate easytags $GOFILE
//go:generate easyjson -all $GOFILE
type ScheduleRequest struct {
	Size             int      `json:"size"`
	TimeMin          string   `json:"timeMin"`
	TimeMax          string   `json:"timeMax"`
	AttendeePersonID []string `json:"attendeePersonId"`
}
