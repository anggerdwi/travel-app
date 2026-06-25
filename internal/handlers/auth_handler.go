package handlers

import(
	"net/http"

	"travel-app-backend/configs"
	"travel-app-backend/internal/dto"
	"travel-app-backend/internal/models"
	"golang.org/x/crypto/bcrypt"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context){
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed hash password",
		})
		return
	}

	user := models.User{
		Name: req.Name,
		Email: req.Email,
		Password: string(hashedPassword),
	}

	if err := configs.DB.Create(&user).Error; err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed create user",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered",
	})
}

func Login(c *gin.Context) {

	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var user models.User

	if err := configs.DB.
		Where("email = ?", req.Email).
		First(&user).Error; err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login success",
	})
}