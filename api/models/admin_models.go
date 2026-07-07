package models

type AdminUser struct {
	Id       int64 `gorm:"primaryKey"`
	Username string
	Password string
	Enabled  bool
}

type AdminRole struct {
	Id   int32 `gorm:"primaryKey"`
	Name string
}

type AdminUserRole struct {
	AdminUserId int64 `gorm:"primaryKey"`
	AdminRoleId int32 `gorm:"primaryKey"`
}
