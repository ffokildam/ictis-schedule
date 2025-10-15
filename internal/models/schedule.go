package models

//go:generate easytags $GOFILE
//go:generate easyjson -all $GOFILE

type Schedule struct {
	UpdateTime string   `json:"updateTime"`
	Monday     []Lesson `json:"monday"`
	Tuesday    []Lesson `json:"tuesday"`
	Wednesday  []Lesson `json:"wednesday"`
	Thursday   []Lesson `json:"thursday"`
	Friday     []Lesson `json:"friday"`
	Saturday   []Lesson `json:"saturday"`
}

type Lesson struct {
	Name    string `json:"name"`
	Topic   string `json:"topic"`
	Type    string `json:"type"`
	RoomID  string `json:"room"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Teacher string `json:"teacher"`
}
