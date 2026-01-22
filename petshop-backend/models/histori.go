package models

import "time"

type Histori struct {
	ID          uint      `gorm:"primaryKey;column:id_histori"`
	IDTransaksi uint      `gorm:"column:id_transaksi"`
	IDKasir     uint      `gorm:"column:id_kasir"`
	Tanggal     time.Time `gorm:"column:tanggal"`
	Aktivitas   string    `gorm:"column:aktivitas"`
	Keterangan  string    `gorm:"column:keterangan"`
}

func (Histori) TableName() string {
	return "histori"
}
