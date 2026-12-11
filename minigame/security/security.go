package security

import (
	context2 "context"
	"errors"
	"fmt"
	"net/url"

	"github.com/silenceper/wechat/v2/minigame/context"
	"github.com/silenceper/wechat/v2/util"
)

const gameMsgSecCheckURL = "https://api.weixin.qq.com/wxa/game/content_spam/msg_sec_check?access_token=%s"

// Security 小游戏内容安全
type Security struct {
	*context.Context
}

// NewSecurity 实例化小游戏内容安全接口
func NewSecurity(ctx *context.Context) *Security {
	return &Security{ctx}
}

// MsgScene 文本检测场景
type MsgScene uint8

const (
	// MsgSceneMaterial 资料
	MsgSceneMaterial MsgScene = iota + 1
	// MsgSceneComment 评论
	MsgSceneComment
	// MsgSceneForum 论坛
	MsgSceneForum
	// MsgSceneSocialLog 社交日志
	MsgSceneSocialLog
	// MsgSceneChat 聊天
	MsgSceneChat
)

// CheckSuggest 文本检测建议
type CheckSuggest string

const (
	// CheckSuggestRisky 拦截
	CheckSuggestRisky CheckSuggest = "risky"
	// CheckSuggestPass 通过
	CheckSuggestPass CheckSuggest = "pass"
)

// CheckLabel 文本检测命中标签
type CheckLabel int

const (
	// CheckLabelNormal 正常
	CheckLabelNormal CheckLabel = 100
	// CheckLabelAdvertisement 营销广告
	CheckLabelAdvertisement CheckLabel = 10001
	// CheckLabelPolitics 时政
	CheckLabelPolitics CheckLabel = 20001
	// CheckLabelPornography 色情
	CheckLabelPornography CheckLabel = 20002
	// CheckLabelAbuse 辱骂
	CheckLabelAbuse CheckLabel = 20003
	// CheckLabelCrime 违法犯罪
	CheckLabelCrime CheckLabel = 20006
	// CheckLabelVulgarity 低俗
	CheckLabelVulgarity CheckLabel = 20012
	// CheckLabelOther 其他
	CheckLabelOther CheckLabel = 21000
)

// GameMsgSecCheckRequest 文本内容安全识别请求，接口版本固定为 2，由 SDK 设置
type GameMsgSecCheckRequest struct {
	OpenID   string   `json:"openid"`             // 用户的 openid
	Scene    MsgScene `json:"scene"`              // 场景枚举值（1 资料；2 评论；3 论坛；4 社交日志；5 聊天）
	Content  string   `json:"content"`            // 需检测的 UTF-8 文本，最多 2500 字
	Nickname string   `json:"nickname,omitempty"` // 用户昵称，选填，使用 UTF-8 编码
}

// GameMsgSecCheckResponse 文本内容安全识别响应
type GameMsgSecCheckResponse struct {
	util.CommonError
	TraceID string                  `json:"trace_id"` // 唯一请求标识
	Result  GameMsgSecCheckResult   `json:"result"`   // 综合结果
	Detail  []GameMsgSecCheckDetail `json:"detail"`   // 详细检测结果
}

// GameMsgSecCheckResult 文本内容安全识别综合结果
type GameMsgSecCheckResult struct {
	Suggest         CheckSuggest `json:"suggest"`          // 检测建议
	Label           CheckLabel   `json:"label"`            // 命中标签
	ReplacedContent string       `json:"replaced_content"` // 替换后的文本，通过时为原文
}

// GameMsgSecCheckDetail 单项检测策略的结果
type GameMsgSecCheckDetail struct {
	Strategy string       `json:"strategy"` // 策略类型
	ErrCode  int64        `json:"errcode"`  // 仅当该值为 0 时，该项结果有效
	Suggest  CheckSuggest `json:"suggest"`  // 检测建议
	Label    CheckLabel   `json:"label"`    // 命中标签
	Keyword  string       `json:"keyword"`  // 命中的自定义关键词
	Prob     uint         `json:"prob"`     // 置信度（0-100）
	Level    uint         `json:"level"`    // 关键词策略返回的级别
}

// GameMsgSecCheck 同步检测小游戏文本内容
func (security *Security) GameMsgSecCheck(in *GameMsgSecCheckRequest) (res GameMsgSecCheckResponse, err error) {
	return security.GameMsgSecCheckContext(context2.Background(), in)
}

// GameMsgSecCheckContext 同步检测小游戏文本内容，支持超时和取消
func (security *Security) GameMsgSecCheckContext(ctx context2.Context, in *GameMsgSecCheckRequest) (res GameMsgSecCheckResponse, err error) {
	if in == nil {
		return res, errors.New("security.GameMsgSecCheck: request is nil")
	}

	accessToken, err := security.GetAccessTokenContext(ctx)
	if err != nil {
		return
	}

	req := struct {
		GameMsgSecCheckRequest
		Version uint `json:"version"`
	}{
		GameMsgSecCheckRequest: *in,
		Version:                2,
	}
	uri := fmt.Sprintf(gameMsgSecCheckURL, url.QueryEscape(accessToken))
	response, err := util.PostJSONContext(ctx, uri, req)
	if err != nil {
		return
	}

	err = util.DecodeWithError(response, &res, "security.GameMsgSecCheck")
	return
}
