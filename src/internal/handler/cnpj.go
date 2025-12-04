package handler

import (
	"math/rand"
	"time"

	"github.com/gaspartv/CNPJ-alphanumeric/src/config"
	"github.com/gin-gonic/gin"
)

type CNPJ struct {
	CNPJ string `json:"cnpj" binding:"required"`
}

type CNPJHandle struct {
	env *config.Env
}

func NewCNPJHandler(env *config.Env) *CNPJHandle {
	return &CNPJHandle{env: env}
}

func (h *CNPJHandle) Validate(ctx *gin.Context) {
	cnpj := ctx.Query("cnpj")
	if cnpj == "" {
		ctx.JSON(400, gin.H{
			"status": 400,
			"error":  "CNPJ é obrigatório.",
		})
		return
	}

	if len(cnpj) != 14 {
		ctx.JSON(400, gin.H{
			"status": 400,
			"error":  "CNPJ deve ter 14 caracteres.",
		})
		return
	}

	dv := digit(cnpj)

	if int(cnpj[12]-'0') != int(dv[0]-'0') || int(cnpj[13]-'0') != int(dv[1]-'0') {
		ctx.JSON(400, gin.H{
			"status": 400,
			"error":  "CNPJ inválido.",
		})
		return
	}

	ctx.JSON(200, gin.H{
		"status":  200,
		"message": "CNPJ válido.",
	})
}

func (h *CNPJHandle) Generate(ctx *gin.Context) {
	alphanumeric := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	cnpj := make([]rune, 12)
	rand.Seed(time.Now().UnixNano())
	for i := range cnpj {
		cnpj[i] = rune(alphanumeric[rand.Intn(len(alphanumeric))])
	}

	dv := digit(string(cnpj))

	cnpj = append(cnpj, []rune(dv)...)

	ctx.JSON(200, gin.H{
		"status": 200,
		"cnpj":   string(cnpj),
	})
}

func digit(cnpj string) string {
	sumDv1 := 0
	sumDv2 := 0
	weightsDv1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	weightsDv2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

	for i := 0; i < 12; i++ {
		digit := int(cnpj[i] - '0')
		sumDv1 += digit * weightsDv1[i]
		sumDv2 += digit * weightsDv2[i]
	}

	remainderDv1 := sumDv1 % 11
	var dv1 int
	if remainderDv1 < 2 {
		dv1 = 0
	} else {
		dv1 = 11 - remainderDv1
	}

	sumDv2 += dv1 * weightsDv2[12]
	remainderDv2 := sumDv2 % 11
	var dv2 int
	if remainderDv2 < 2 {
		dv2 = 0
	} else {
		dv2 = 11 - remainderDv2
	}

	return string([]rune{rune(dv1 + '0'), rune(dv2 + '0')})
}
