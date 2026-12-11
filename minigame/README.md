# 微信小游戏

[官方文档](https://developers.weixin.qq.com/minigame/dev/api-backend/)

## 快速入门

以下示例从服务端通过 HTTPS 同步检测小游戏聊天文本。SDK 会获取并缓存 `access_token`，并自动设置 `version: 2`。

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    "github.com/silenceper/wechat/v2"
    "github.com/silenceper/wechat/v2/cache"
    "github.com/silenceper/wechat/v2/minigame/config"
    "github.com/silenceper/wechat/v2/minigame/security"
)

func main() {
    wc := wechat.NewWechat()
    game := wc.GetMiniGame(&config.Config{
        AppID:     os.Getenv("WECHAT_APP_ID"),
        AppSecret: os.Getenv("WECHAT_APP_SECRET"),
        Cache:     cache.NewMemory(),
    })

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    res, err := game.GetSecurity().GameMsgSecCheckContext(ctx, &security.GameMsgSecCheckRequest{
        OpenID:  os.Getenv("WECHAT_OPEN_ID"),
        Scene:   security.MsgSceneChat,
        Content: "今天一起组队吗？",
    })
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Println(res.TraceID, res.Result.Suggest, res.Result.Label)
}
```

`err == nil` 表示接口调用成功，不代表文本通过审核。根据 `res.Result.Suggest` 判断审核结果；`res.Result.ReplacedContent` 为替换后的文本，通过时为原文。

已实现的接口见[小游戏 API 列表](../doc/api/minigame.md)。