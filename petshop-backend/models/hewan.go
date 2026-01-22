package models

type Hewan struct {
	ID          uint   `gorm:"primaryKey;column:id_hewan"`
	IDPelanggan uint   `gorm:"column:id_pelanggan"`
	Jenis       string `gorm:"column:jenis_hewan"`
	Ras         string `gorm:"column:ras"`
	Umur        int    `gorm:"column:umur"`
}

func (Hewan) TableName() string {
	return "hewan"
}
