package JWT

import "github.com/golang-jwt/jwt/v5"

var JWT_SECRET = []byte("CJJ_BackTime")

type JWTStruct struct {
	UserID string `json:"userID"`
	jwt.RegisteredClaims
}
