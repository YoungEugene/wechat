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
    "github.com/silenceper/wechat/v2/minigame/storage"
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

## 图片内容安全识别

图片链接必须能被微信的检测服务器下载，支持 jpg、jpeg、png、bmp、tif、tiff、webp、gif，单个文件不超过 10MB。SDK 固定发送 `version: 2` 和 `media_type: 2`。接口通常在 3 秒内返回，建议把超时设为 5 秒；获取 `access_token` 与图片检测共用这个时间。

```go
ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

imageRes, err = game.GetSecurity().GameMediaCheckContext(ctx, &security.GameMediaCheckRequest{
    OpenID:   os.Getenv("WECHAT_OPEN_ID"),
    Scene:    security.MsgSceneMaterial,
    MediaURL: "https://example.com/avatar.png",
})
if err != nil {
    fmt.Println(err)
    return
}

fmt.Println(imageRes.TraceID, imageRes.Result.Suggest, imageRes.Result.Label)
```

`err == nil` 同样只表示调用成功。`CheckSuggestPass` 表示通过，`CheckSuggestRisky` 表示应拦截。资料场景的头像建议定期重新检测。

## 上报用户数据

以下示例把排行榜分数写入用户 CloudStorage。`SessionKey` 来自用户登录态，SDK 会用它对实际 JSON 请求体计算 `hmac_sha256`，并设置查询参数 `signature` 和 `sig_method`。获取 `access_token` 与上报共用同一个超时。

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()

_, err = game.GetStorage().SetUserStorageContext(ctx, &storage.SetUserStorageRequest{
    OpenID:     os.Getenv("WECHAT_OPEN_ID"),
    SessionKey: os.Getenv("WECHAT_SESSION_KEY"),
    KVList: []storage.UserStorageKV{{
        Key:   "score",
        Value: `{"wxgame":{"score":16,"update_time":1513080573},"cost_ms":36500}`,
    }},
})
if err != nil {
    fmt.Println(err)
    return
}
```

`value` 可以是数字。展示在小游戏中心的排行榜则必须使用上面这种 JSON 字符串：`wxgame.score` 为分数，`wxgame.update_time` 为 Unix 时间戳，耗时等自定义数据放在 `wxgame` 同级。每个用户最多 128 对数据；每个 key 不超过 128 字节，每对 key 与 value 合计不超过 1024 字节。

已计算签名时，可以不传 `SessionKey`，改为传入 `Signature` 和 `SigMethod`。签名原文必须使用 `storage.MarshalUserStorageBody` 返回的字节。

已实现的接口见[小游戏 API 列表](../doc/api/minigame.md)。