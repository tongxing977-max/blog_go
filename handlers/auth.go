package handlers

import (
	"star_blog/config"
	"star_blog/models"
	"star_blog/utils"

	"fmt"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		db:  db,
		cfg: cfg,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AutoLoginRequest struct {
	Token string `json:"token" binding:"required"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	NickName string `json:"nickName"`
	HeadImg  string `json:"headImg"`
}

type Request struct {
	Email string `json:"email"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var user models.User
	if err := h.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			BadRequestResponse(c, "none")
			return
		}
		InternalErrorResponse(c, "database error")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		BadRequestResponse(c, "pwderr")
		return
	}

	var userInfo models.UserInfo
	h.db.Where("user_id = ?", user.ID).FirstOrCreate(&userInfo, models.UserInfo{UserID: user.ID})

	// 生成JWT Token
	jwtToken, err := utils.GenerateToken(user.ID, user.Username, h.cfg)
	if err != nil {
		InternalErrorResponse(c, "failed to generate token")
		return
	}

	response := LoginResponse{
		Token:    jwtToken,
		NickName: userInfo.NickName,
		HeadImg:  userInfo.HeadImg,
	}

	SuccessResponse(c, response)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	var existingUser models.User
	if err := h.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		BadRequestResponse(c, "repeat")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		InternalErrorResponse(c, "failed to hash password")
		return
	}

	newUser := models.User{
		Username: req.Username,
		Password: string(hashedPassword),
		IsActive: true,
	}

	if err := h.db.Create(&newUser).Error; err != nil {
		InternalErrorResponse(c, "failed to create user")
		return
	}

	userInfo := models.UserInfo{
		UserID: newUser.ID,
	}
	h.db.Create(&userInfo)

	// 生成JWT Token
	jwtToken, err := utils.GenerateToken(newUser.ID, newUser.Username, h.cfg)
	if err != nil {
		InternalErrorResponse(c, "failed to generate token")
		return
	}

	response := LoginResponse{
		Token:    jwtToken,
		NickName: userInfo.NickName,
		HeadImg:  userInfo.HeadImg,
	}

	SuccessResponse(c, response)
}

func (h *AuthHandler) AutoLogin(c *gin.Context) {
	var req AutoLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	// 解析JWT Token
	claims, err := utils.ParseToken(req.Token, h.cfg)
	if err != nil {
		BadRequestResponse(c, "tokenTimeout")
		return
	}

	// 根据token中的用户ID查询用户信息
	var user models.User
	if err := h.db.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		BadRequestResponse(c, "user not found")
		return
	}

	var userInfo models.UserInfo
	h.db.Where("user_id = ?", user.ID).First(&userInfo)

	response := LoginResponse{
		Token:    req.Token,  // 返回原token
		NickName: userInfo.NickName,
		HeadImg:  userInfo.HeadImg,
	}

	SuccessResponse(c, response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req AutoLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequestResponse(c, "invalid request parameters")
		return
	}

	// JWT是无状态的，通常不需要服务端删除
	// 如果需要真正的登出，可以考虑使用黑名单机制
	// 这里简单返回成功，客户端删除token即可
	SuccessResponse(c, "ok")
}

func (h *AuthHandler) SendEmailCode(c *gin.Context) {
    var req Request
    if err := c.ShouldBindJSON(&req); err != nil {
        BadRequestResponse(c, "invalid email")
        return
    }

    // 生成6位验证码
    code := fmt.Sprintf("%06d", rand.Intn(1000000))

    // 存到 Redis，5 分钟过期
    err := h.redis.Set(c, "email:verify:"+req.Email, code, 5*time.Minute).Err()
    if err != nil {
        InternalErrorResponse(c, "failed to save code")
        return
    }

    // 发邮件
    subject := "注册验证码"
    body := fmt.Sprintf("您的注册验证码是：%s，有效期5分钟。", code)
    if err := utils.SendEmail(req.Email, subject, body, h.cfg.Email.From, h.cfg.Email.Password); err != nil {
        InternalErrorResponse(c, "failed to send email")
        return
    }

    SuccessResponse(c, "验证码已发送，请查收邮箱")
}


