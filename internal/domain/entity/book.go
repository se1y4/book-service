package entity

type Book struct {
	ID     int64  `gorm:"column:id;primaryKey" json:"id"`
	Author string `gorm:"column:author" json:"author"`
	Book   string `gorm:"column:book" json:"book"`
}

func (Book) TableName() string {
	return "books"
}
