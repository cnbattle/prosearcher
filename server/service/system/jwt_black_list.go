package system

import (
	"context"

	"go.uber.org/zap"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
)

type JwtService struct{}

// @function: JsonInBlacklist
// @description: Blacklist JWT.
// @param: jwtList model.JwtBlacklist
// @return: err error

func (jwtService *JwtService) JsonInBlacklist(jwtList system.JwtBlacklist) (err error) {
	err = global.GVA_DB.Create(&jwtList).Error
	if err != nil {
		return
	}
	global.BlackCache.SetDefault(jwtList.Jwt, struct{}{})
	return
}

// @function: IsBlacklist
// @description: Check if the JWT is in the blacklist.
// @param: jwt string
// @return: bool

func (jwtService *JwtService) IsBlacklist(jwt string) bool {
	_, ok := global.BlackCache.Get(jwt)
	return ok
	// The following is an alternative way to check if JWT is in the database blacklist.
	// err := global.GVA_DB.Where("jwt = ?", jwt).First(&system.JwtBlacklist{}).Error
	// isNotFound := errors.Is(err, gorm.ErrRecordNotFound)
	// return !isNotFound
}

// @function: GetRedisJWT
// @description: Retrieve JWT from Redis.
// @param: userName string
// @return: redisJWT string, err error

func (jwtService *JwtService) GetRedisJWT(userName string) (redisJWT string, err error) {
	redisJWT, err = global.GVA_REDIS.Get(context.Background(), userName).Result()
	return redisJWT, err
}

// @function: SetRedisJWT
// @description: Store JWT in Redis with an expiration time.
// @param: jwt string, userName string
// @return: err error

func (jwtService *JwtService) SetRedisJWT(jwt string, userName string) (err error) {
	// The expiration time here is equal to the JWT expiration time.
	dr, err := utils.ParseDuration(global.GVA_CONFIG.JWT.ExpiresTime)
	if err != nil {
		return err
	}
	timer := dr
	err = global.GVA_REDIS.Set(context.Background(), userName, jwt, timer).Err()
	return err
}

// LoadAll loads all JWTs from the database into the BlackCache.
func LoadAll() {
	var data []string
	err := global.GVA_DB.Model(&system.JwtBlacklist{}).Select("jwt").Find(&data).Error
	if err != nil {
		global.GVA_LOG.Error("Failed to load JWT blacklist from the database!", zap.Error(err))
		return
	}
	for i := 0; i < len(data); i++ {
		global.BlackCache.SetDefault(data[i], struct{}{})
	} // Add JWT blacklist to BlackCache
}
