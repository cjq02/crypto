package model

import "time"

// User 单用户账号（密码哈希不落 JSON）
type User struct {
	ID        uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Username  string     `json:"username" gorm:"size:64;uniqueIndex;not null"`
	Password  string     `json:"-" gorm:"size:256;not null"`
	IsAdmin   bool       `json:"isAdmin" gorm:"default:true"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"-" gorm:"index"`
}

func (User) TableName() string { return "users" }

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required,min=6,max=100"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=100"`
}

type LoginResponse struct {
	Token string   `json:"token"`
	User  UserInfo `json:"user"`
}

type UserInfo struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"isAdmin"`
}
