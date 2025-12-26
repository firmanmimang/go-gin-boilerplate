package product

type Product struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:200"`
	Price int    `gorm:"size:200"`
}
