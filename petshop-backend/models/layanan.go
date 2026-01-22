package models

type Layanan struct {
	ID    uint   `json:"id" gorm:"column:id_layanan"`
	Nama  string `json:"nama" gorm:"column:nama_layanan"`
	Harga int    `json:"harga"`
}

func (Layanan) TableName() string {
	return "layanan"
}
