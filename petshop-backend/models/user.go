package models

type User struct {
	ID          uint   `gorm:"primaryKey;column:id_user"`
	IDPelanggan uint   `gorm:"column:id_pelanggan"`
	Email       string `gorm:"column:email"`
	Password    string `gorm:"column:password"`
	Role        string `gorm:"column:role"`
}

func (User) TableName() string {
	return "user"
}
