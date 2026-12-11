// Package config 微信小游戏配置
package config

import "github.com/silenceper/wechat/v2/cache"

// Config 微信小游戏配置
type Config struct {
	AppID       string `json:"app_id"`
	AppSecret   string `json:"app_secret"`
	Cache       cache.Cache
	UseStableAK bool // 使用稳定版 access_token
}
