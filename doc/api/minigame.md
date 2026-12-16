# 小游戏

## 内容安全

- 文本内容安全识别（`gameMsgSecCheck`）：`POST /wxa/game/content_spam/msg_sec_check`
  - 使用 `GetSecurity().GameMsgSecCheck` 或 `GetSecurity().GameMsgSecCheckContext`。
  - 仅封装服务端 HTTPS 调用。请求示例见[快速入门](../../minigame/README.md)。
- 图片内容安全识别（`gamesecurity.mediaCheck`）：`POST /wxa/game/content_spam/media_check_sync`
  - 使用 `GetSecurity().GameMediaCheck` 或 `GetSecurity().GameMediaCheckContext`。
  - SDK 固定发送 `version: 2` 和 `media_type: 2`。仅封装服务端 HTTPS 调用。

## 云存储

- 上报用户数据（`storage.setUserStorage`）：`POST /wxa/set_user_storage`
  - 使用 `GetStorage().SetUserStorage` 或 `GetStorage().SetUserStorageContext`。
  - 传入 `SessionKey` 时，SDK 用 `hmac_sha256` 对实际请求体签名。仅封装服务端 HTTPS 调用。