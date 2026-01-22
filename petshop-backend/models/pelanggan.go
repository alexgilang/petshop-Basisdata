package models

type Pelanggan struct {
    ID     uint   `gorm:"primaryKey;column:id_pelanggan"`
    Nama   string `gorm:"column:nama_pelanggan"`
    NoHP   string `gorm:"column:no_hp"`
    Alamat string `gorm:"column:alamat"`
}

func (Pelanggan) TableName() string {
    return "pelanggan"
}