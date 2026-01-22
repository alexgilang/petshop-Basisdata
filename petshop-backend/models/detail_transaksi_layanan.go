package models

type DetailTransaksiLayanan struct {
	ID          uint `gorm:"primaryKey;column:id_detail"`
	IDTransaksi uint `gorm:"column:id_transaksi"`
	IDLayanan   uint `gorm:"column:id_layanan"`
	Subtotal    int  `gorm:"column:subtotal"`
}

func (DetailTransaksiLayanan) TableName() string {
	return "detail_transaksi_layanan"
}
