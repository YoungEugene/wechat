# 小游戏

## 内容安全

- 文本内容安全识别（`gameMsgSecCheck`）：`POST /wxa/game/content_spam/msg_sec_check`
  - 使用 `GetSecurity().GameMsgSecCheck` 或 `GetSecurity().GameMsgSecCheckContext`。
  - 仅封装服务端 HTTPS 调用。请求示例见[快速入门](../../minigame/README.md)。