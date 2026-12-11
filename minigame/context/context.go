package context

import (
	"github.com/silenceper/wechat/v2/credential"
	"github.com/silenceper/wechat/v2/minigame/config"
)

// Context 小游戏 API 共享的配置和凭证
type Context struct {
	*config.Config
	credential.AccessTokenContextHandle
}
