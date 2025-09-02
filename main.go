package main

import (
	"errors"
	"log"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

type User struct {
	Id       int
	Email    string
	Password string
}

func isValidEmail(user User) error {
	reEmail, err := regexp.Compile("^[a-zA-Z0-9._-]+@[a-zA-Z0-9.-]+.[a-zA-Z]{2,4}$")
	if err != nil {
		return err
	}

	if isEmailMatched := reEmail.Match([]byte(user.Email)); !isEmailMatched {
		return errors.New("format email salah, gunakan format seperti: user@email.com")
	}

	return nil
}

func isValidPassword(user User) error {

	if len(user.Password) < 8 {
		return errors.New("password minimal 8 karakter")
	}

	reUpper := regexp.MustCompile(`[A-Z]`)
	if !reUpper.MatchString(user.Password) {
		return errors.New("password harus mengandung huruf besar")
	}

	reLower := regexp.MustCompile(`[a-z]`)
	if !reLower.MatchString(user.Password) {
		return errors.New("password harus mengandung huruf kecil")
	}

	reSpecial := regexp.MustCompile(`[#!?@$%^&*-]`)
	if !reSpecial.MatchString(user.Password) {
		return errors.New("password harus mengandung karakter spesial")
	}

	return nil
}

func main() {
	var userStore = make(map[string]User)

	router := gin.Default()

	// ================= Register =================

	router.POST("/register", func(ctx *gin.Context) {
		body := User{}

		if err := ctx.ShouldBind(&body); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error":   err.Error(),
				"success": false,
			})
		}

		if err := isValidEmail(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   err.Error(),
				"success": false,
			})
			return
		}

		if err := isValidPassword(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   err.Error(),
				"success": false,
			})
			return
		}

		user, exist := userStore[body.Email]
		if exist || user.Id == body.Id {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Id user telah digunakan!",
				"success": false,
			})
			return
		}

		userStore[body.Email] = User{
			Email:    body.Email,
			Password: body.Password,
		}

		log.Println("User Registered : ", body)

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"body":    body,
		})

	})

	// ================= Login =================

	router.POST("/login", func(ctx *gin.Context) {
		body := User{}

		if err := ctx.ShouldBind(&body); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error":   err.Error(),
				"success": false,
			})
			return
		}

		if err := isValidEmail(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Username/Password salah!",
				"success": false,
			})
			return
		}

		if err := isValidPassword(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Username/Password salah!",
				"success": false,
			})
			return
		}

		user, exist := userStore[body.Email]
		if !exist || user.Password != body.Password {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Username tidak ditemukan!",
				"success": false,
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"body":    body,
		})
	})

	router.Run(":8080")
}
