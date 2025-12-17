package model

import (
	"awesomeProject1/setting"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name      string    `json:"name" gorm:"type:varchar(255);unique"`
	Password  string    `json:"password" gorm:"type:varchar(255)"`
	Lastlogin time.Time `json:"lastlogin"`
}

type JWts struct {
	gorm.Model
	Token    string    `json:"token" gorm:"size:255;not null"`
	ExpireAt time.Time `json:"expire_at" gorm:"not null"`
}

type Article struct {
	gorm.Model
	Title     string `json:"title" gorm:"type:varchar(255);not null"`
	Content   string `json:"content" gorm:"type:text"`
	Image     string `json:"image" gorm:"type:varchar(255)"`
	Author    User   `gorm:"foreignKey:AuthorID"`
	AuthorID  uint   `json:"author_id" gorm:"not null"`
	Status    string `json:"status" gorm:"not null;type:varchar(200);default:'draft'"`
	ViewCount int    `json:"view_count" gorm:"type:int(11);not null;default:0"`
}
type Comment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	ArticleID uint      `json:"article_id" gorm:"not null"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt time.Time `json:"created_at"`
}

var dsn = fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
	setting.MySQLSetting.User,
	setting.MySQLSetting.Password,
	setting.MySQLSetting.Host,
	setting.MySQLSetting.Name)
var DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
	// 禁止创建数据表的外键约束
	DisableForeignKeyConstraintWhenMigrating: true,
})

func Setup() {
	err := DB.AutoMigrate(&User{})
	if err != nil {
		return
	}
	err1 := DB.AutoMigrate(&JWts{})
	if err1 != nil {
		return
	}
	err2 := DB.AutoMigrate(&Article{})
	if err2 != nil {
		return
	}
	if err3 := DB.AutoMigrate(&Comment{}); err3 != nil {
		return
	}
	sqlDB, _ := DB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
}
