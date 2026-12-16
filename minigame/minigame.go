package minigame

import (
	"github.com/silenceper/wechat/v2/credential"
	"github.com/silenceper/wechat/v2/minigame/config"
	"github.com/silenceper/wechat/v2/minigame/context"
	"github.com/silenceper/wechat/v2/minigame/security"
	"github.com/silenceper/wechat/v2/minigame/storage"
)

const accessTokenCacheKeyPrefix = "gowechat_minigame_"

// MiniGame 微信小游戏相关 API
type MiniGame struct {
	ctx *context.Context
}

// NewMiniGame 实例化小游戏 API
func NewMiniGame(cfg *config.Config) *MiniGame {
	var defaultAkHandle credential.AccessTokenContextHandle
	if cfg.UseStableAK {
		defaultAkHandle = credential.NewStableAccessToken(cfg.AppID, cfg.AppSecret, accessTokenCacheKeyPrefix, cfg.Cache)
	} else {
		defaultAkHandle = credential.NewDefaultAccessToken(cfg.AppID, cfg.AppSecret, accessTokenCacheKeyPrefix, cfg.Cache)
	}
	ctx := &context.Context{
		Config:                   cfg,
		AccessTokenContextHandle: defaultAkHandle,
	}
	return &MiniGame{ctx}
}

// SetAccessTokenHandle 自定义 access_token 获取方式
func (miniGame *MiniGame) SetAccessTokenHandle(accessTokenHandle credential.AccessTokenHandle) {
	miniGame.ctx.AccessTokenContextHandle = credential.AccessTokenCompatibleHandle{
		AccessTokenHandle: accessTokenHandle,
	}
}

// SetAccessTokenContextHandle 自定义 access_token 获取方式
func (miniGame *MiniGame) SetAccessTokenContextHandle(accessTokenContextHandle credential.AccessTokenContextHandle) {
	miniGame.ctx.AccessTokenContextHandle = accessTokenContextHandle
}

// GetContext 获取小游戏上下文
func (miniGame *MiniGame) GetContext() *context.Context {
	return miniGame.ctx
}

// GetSecurity 获取小游戏内容安全接口
func (miniGame *MiniGame) GetSecurity() *security.Security {
	return security.NewSecurity(miniGame.ctx)
}

// GetStorage 获取小游戏云存储接口
func (miniGame *MiniGame) GetStorage() *storage.Storage {
	return storage.NewStorage(miniGame.ctx)
}
