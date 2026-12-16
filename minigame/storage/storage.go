package storage

import (
	"bytes"
	context2 "context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"

	"github.com/silenceper/wechat/v2/minigame/context"
	"github.com/silenceper/wechat/v2/util"
)

const (
	setUserStorageURL   = "https://api.weixin.qq.com/wxa/set_user_storage"
	sigMethodHMACSHA256 = "hmac_sha256"
)

// Storage 小游戏云存储
type Storage struct {
	*context.Context
}

// NewStorage 实例化小游戏云存储接口
func NewStorage(ctx *context.Context) *Storage {
	return &Storage{ctx}
}

// UserStorageKV 一条上报的托管数据。
// value 可以是数字；用于微信排行榜时必须是 JSON 对象序列化后的字符串，顶层包含 wxgame.score 和 wxgame.update_time。
type UserStorageKV struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// SetUserStorageRequest 上报用户数据请求
type SetUserStorageRequest struct {
	OpenID     string          // 用户 openid
	SessionKey string          // 用户登录态 session_key；由 SDK 对实际请求体计算 hmac_sha256 签名
	Signature  string          // 调用方已计算的签名；SessionKey 为空时使用
	SigMethod  string          // 调用方签名的哈希方法，如 hmac_sha256；传入 Signature 时必填
	KVList     []UserStorageKV // 要上报的 key-value 数据
}

// SetUserStorageResponse 上报用户数据响应
type SetUserStorageResponse struct {
	util.CommonError
}

// SetUserStorage 上报用户托管数据
func (storage *Storage) SetUserStorage(in *SetUserStorageRequest) (res SetUserStorageResponse, err error) {
	return storage.SetUserStorageContext(context2.Background(), in)
}

// SetUserStorageContext 上报用户托管数据，支持超时和取消
func (storage *Storage) SetUserStorageContext(ctx context2.Context, in *SetUserStorageRequest) (res SetUserStorageResponse, err error) {
	if in == nil {
		return res, errors.New("storage.SetUserStorage: request is nil")
	}
	if in.OpenID == "" {
		return res, errors.New("storage.SetUserStorage: openid is empty")
	}
	if len(in.KVList) == 0 {
		return res, errors.New("storage.SetUserStorage: kv_list is empty")
	}

	body, err := MarshalUserStorageBody(in.KVList)
	if err != nil {
		return res, err
	}
	signature, sigMethod := in.Signature, in.SigMethod
	if in.SessionKey != "" {
		signature = SignUserStorage(in.SessionKey, body)
		sigMethod = sigMethodHMACSHA256
	}
	if signature == "" {
		return res, errors.New("storage.SetUserStorage: session_key or signature is empty")
	}
	if sigMethod == "" {
		return res, errors.New("storage.SetUserStorage: sig_method is empty")
	}

	accessToken, err := storage.GetAccessTokenContext(ctx)
	if err != nil {
		return
	}
	query := url.Values{}
	query.Set("access_token", accessToken)
	query.Set("openid", in.OpenID)
	query.Set("signature", signature)
	query.Set("sig_method", sigMethod)
	response, err := util.HTTPPostContext(ctx, setUserStorageURL+"?"+query.Encode(), body, map[string]string{
		"Content-Type": "application/json;charset=utf-8",
	})
	if err != nil {
		return
	}
	err = util.DecodeWithError(response, &res, "storage.SetUserStorage")
	return
}

// MarshalUserStorageBody 生成实际上报的 JSON。
// 自行计算 signature 时，签名原文必须是返回的字节，不能另做格式化。
func MarshalUserStorageBody(kvList []UserStorageKV) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(struct {
		KVList []UserStorageKV `json:"kv_list"`
	}{KVList: kvList})
	if err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// SignUserStorage 计算用户登录态签名，结果为小写十六进制的 hmac_sha256。
func SignUserStorage(sessionKey string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(sessionKey))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
