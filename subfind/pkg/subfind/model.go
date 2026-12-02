package subfind

type Model struct {
	ID       int
	WildCard string   `json:"wildcard"`
	Domain   string   `json:"domain"`
	Subs     []string `gorm:"serializer:json;type:jsonb" json:"subs"`
	Tag      string   `json:"tag"`
}

func (Model) TableName() string {
	return "subfind"
}
