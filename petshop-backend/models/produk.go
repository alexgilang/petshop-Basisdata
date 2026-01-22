package models

type Produk struct {
    ID       uint    `json:"id" gorm:"column:id_produk"`
    Nama     string  `json:"nama" gorm:"column:nama_produk"`
    Kategori string  `json:"kategori"`
    Harga    float64 `json:"harga" gorm:"type:decimal(15,2)"`
    Stok     int     `json:"stok"`
}

func (Produk) TableName() string {
    return "produk"
}