package models

type Kasir struct {
	ID       uint   `gorm:"primaryKey;column:id_kasir"`
	Nama     string `gorm:"column:nama_kasir"`
	Username string `gorm:"column:username"`
	NoHP     string `gorm:"column:no_hp"`
	Shift    string `gorm:"column:shift"`
	Status   string `gorm:"column:status"`
}

func (Kasir) TableName() string {
	return "kasir"
}
