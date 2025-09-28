package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"uniqueIndex;size:150"`
	Password  string    `json:"-" gorm:"size:128"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserInfo struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	HeadImg  string `json:"head_img" gorm:"size:200"`
	NickName string `json:"nick_name" gorm:"size:200"`
	UserID   uint   `json:"user_id" gorm:"uniqueIndex"`
	User     User   `json:"user" gorm:"foreignKey:UserID"`
}

func (u *UserInfo) GetUserInfoName() string {
	if u.NickName != "" {
		return u.NickName
	}
	return u.User.Username
}

type Category struct {
	ID       uint        `json:"id" gorm:"primaryKey"`
	Name     string      `json:"name" gorm:"size:80"`
	ParentID *uint       `json:"parent_id"`
	Parent   *Category   `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Category  `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Articles []Article   `json:"articles,omitempty" gorm:"foreignKey:CategoryID"`
}

type Article struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title" gorm:"size:80"`
	Cover       string     `json:"cover" gorm:"size:300"`
	Description string     `json:"description" gorm:"size:200"`
	Content     string     `json:"content" gorm:"type:text"`
	ViewCount   int        `json:"view_count" gorm:"default:0"`
	IsDeleted   bool       `json:"is_deleted" gorm:"default:false"`
	UserID      uint       `json:"user_id"`
	User        User       `json:"user" gorm:"foreignKey:UserID"`
	CategoryID  *uint      `json:"category_id"`
	Category    *Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
	DeletedBy   *uint      `json:"deleted_by"`
	DeletedUser *User      `json:"deleted_user,omitempty" gorm:"foreignKey:DeletedBy"`
	Comments    []Comment  `json:"comments,omitempty" gorm:"foreignKey:ArticleID"`
	Likes       []Like     `json:"likes,omitempty" gorm:"foreignKey:ArticleID"`
	Favorites   []Favorite `json:"favorites,omitempty" gorm:"foreignKey:ArticleID"`
	PayOrders   []PayOrder `json:"pay_orders,omitempty" gorm:"foreignKey:ArticleID"`
}

type Comment struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	Text      string  `json:"text" gorm:"size:120"`
	UserID    uint    `json:"user_id"`
	User      User    `json:"user" gorm:"foreignKey:UserID"`
	ArticleID uint    `json:"article_id"`
	Article   Article `json:"article" gorm:"foreignKey:ArticleID"`
	CreatedAt time.Time `json:"created_at"`
}

type Favorite struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	UserID    uint    `json:"user_id"`
	User      User    `json:"user" gorm:"foreignKey:UserID"`
	ArticleID uint    `json:"article_id"`
	Article   Article `json:"article" gorm:"foreignKey:ArticleID"`
	CreatedAt time.Time `json:"created_at"`
}

type Like struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	UserID    uint    `json:"user_id"`
	User      User    `json:"user" gorm:"foreignKey:UserID"`
	ArticleID uint    `json:"article_id"`
	Article   Article `json:"article" gorm:"foreignKey:ArticleID"`
	CreatedAt time.Time `json:"created_at"`
}

type PayOrder struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	OrderID   string  `json:"order_id" gorm:"size:80"`
	Price     string  `json:"price" gorm:"size:80"`
	Status    bool    `json:"status" gorm:"default:false"`
	UserID    uint    `json:"user_id"`
	User      User    `json:"user" gorm:"foreignKey:UserID"`
	ArticleID uint    `json:"article_id"`
	Article   Article `json:"article" gorm:"foreignKey:ArticleID"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type JobManage struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	Content    string     `json:"content" gorm:"size:80"`
	IsComplete bool       `json:"is_complete" gorm:"default:false"`
	UserID     uint       `json:"user_id"`
	User       User       `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type Token struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Key       string    `json:"key" gorm:"uniqueIndex;size:40"`
	UserID    uint      `json:"user_id" gorm:"uniqueIndex"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt time.Time `json:"created_at"`
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&UserInfo{},
		&Category{},
		&Article{},
		&Comment{},
		&Favorite{},
		&Like{},
		&PayOrder{},
		&JobManage{},
		&Token{},
	)
}