package user

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `gorm:"size:200"`
	Email        string `gorm:"size:200;uniqueIndex"`
	PasswordHash string `gorm:"size:200"`
}
