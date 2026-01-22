package models

import "time"

type LaporanTransaksi struct {
	IDTransaksi   uint      `gorm:"column:id_transaksi"`
	NamaPelanggan string    `gorm:"column:nama_pelanggan"`
	NamaKasir     string    `gorm:"column:nama_kasir" `
	Tanggal       time.Time `gorm:"column:tanggal" `
	TotalHarga    int       `gorm:"column:total_harga" `
	Aktivitas     string    `gorm:"column:aktivitas"`
}

func (LaporanTransaksi) TableName() string {
	return "v_laporan_transaksi"
}
