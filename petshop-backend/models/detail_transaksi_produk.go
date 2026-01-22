package models

type DetailTransaksiProduk struct {
	ID          uint `gorm:"primaryKey;column:id_detail"`
	IDTransaksi uint `gorm:"column:id_transaksi"`
	IDProduk    uint `gorm:"column:id_produk"`
	Qty         int  `gorm:"column:qty"`
	Subtotal    int  `gorm:"column:subtotal"`
}

func (DetailTransaksiProduk) TableName() string {
	return "detail_transaksi_produk"
}
