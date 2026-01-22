package models

import "time"

type Transaksi struct {
	ID          uint      `gorm:"primaryKey;column:id_transaksi"`
	IDPelanggan uint      `gorm:"column:id_pelanggan"`
	IDKasir     uint      `gorm:"column:id_kasir"`
	Tanggal     time.Time `gorm:"column:tanggal"`
	TotalHarga  int       `gorm:"column:total_harga"`
}

func (Transaksi) TableName() string {
	return "transaksi"
}
