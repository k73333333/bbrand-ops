package middleware

import (
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v4"
)

type Claims struct {
	UserId   uint   `json:"user_id"`
	Username string `json:"username"`
	RoleId   uint   `json:"role_id"`
	jwt.RegisteredClaims
}

func JWTAuth(r *ghttp.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "未登录",
			"data": nil,
		})
		r.Exit()
		return
	}
	
	token = token[7:]
	
	claims := &Claims{}
	secret := g.Config().MustGet(r.Context(), "jwt.secret").String()
	
	t, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	
	if err != nil || !t.Valid {
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "token无效",
			"data": nil,
		})
		r.Exit()
		return
	}
	
	r.SetCtxVar("userId", claims.UserId)
	r.SetCtxVar("username", claims.Username)
	r.SetCtxVar("roleId", claims.RoleId)
	
	r.Middleware.Next()
}

func GenerateToken(userId uint, username string, roleId uint) (string, error) {
	secret := g.Config().MustGet(nil, "jwt.secret").String()
	expire := g.Config().MustGet(nil, "jwt.expire").Int()
	
	claims := Claims{
		UserId:   userId,
		Username: username,
		RoleId:   roleId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(gconv.Int64(expire) * 1000000000))),
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseToken(tokenString string) (*Claims, error) {
	secret := g.Config().MustGet(nil, "jwt.secret").String()
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, gerror.New("token无效")
	}
	return claims, nil
}
