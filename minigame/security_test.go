package minigame_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/cache"
	"github.com/silenceper/wechat/v2/minigame/config"
	"github.com/silenceper/wechat/v2/minigame/security"
	"github.com/silenceper/wechat/v2/util"
)

func TestGameMsgSecCheckIntegration(t *testing.T) {
	if os.Getenv("WECHAT_MINIGAME_INTEGRATION") != "1" {
		t.Skip("设置 WECHAT_MINIGAME_INTEGRATION=1 后才会调用微信接口")
	}

	cfg := &config.Config{
		AppID:     os.Getenv("WECHAT_APP_ID"),
		AppSecret: os.Getenv("WECHAT_APP_SECRET"),
		Cache:     cache.NewMemory(),
	}
	openID := os.Getenv("WECHAT_OPEN_ID")
	if cfg.AppID == "" || cfg.AppSecret == "" || openID == "" {
		t.Fatal("请设置 WECHAT_APP_ID、WECHAT_APP_SECRET 和同一小游戏下的 WECHAT_OPEN_ID")
	}

	checker := wechat.NewWechat().GetMiniGame(cfg).GetSecurity()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := checker.GameMsgSecCheckContext(ctx, &security.GameMsgSecCheckRequest{
		OpenID:  openID,
		Scene:   security.MsgSceneChat,
		Content: "今天一起组队吗？",
	})
	if err != nil {
		var apiErr *util.CommonError
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			t.Fatal("调用超时：获取 access_token 和文本审核共用 1 秒")
		case errors.As(err, &apiErr):
			t.Fatalf("微信接口返回错误：errcode=%d，trace_id=%q", apiErr.ErrCode, res.TraceID)
		default:
			// HTTP 错误可能包含凭证所在的 URL，不直接将错误文本写入日志。
			t.Fatalf("获取凭证或调用文本审核失败（%T）", err)
		}
	}

	switch res.Result.Suggest {
	case security.CheckSuggestPass:
		t.Logf("通过：trace_id=%q，label=%d", res.TraceID, res.Result.Label)
	case security.CheckSuggestRisky:
		t.Logf("拦截：trace_id=%q，label=%d，替换文本=%q", res.TraceID, res.Result.Label, res.Result.ReplacedContent)
	default:
		t.Fatalf("未知审核建议：suggest=%q，trace_id=%q", res.Result.Suggest, res.TraceID)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestGameMsgSecCheckTimeout(t *testing.T) {
	originalClient := util.DefaultHTTPClient
	t.Cleanup(func() { util.DefaultHTTPClient = originalClient })
	checker := wechat.NewWechat().GetMiniGame(&config.Config{
		AppID: "test-app", AppSecret: "test-secret", Cache: cache.NewMemory(),
	}).GetSecurity()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	deadline, _ := ctx.Deadline()
	util.DefaultHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			defer req.Body.Close()
		}
		if got, ok := req.Context().Deadline(); !ok || !got.Equal(deadline) {
			t.Fatalf("%s 未使用调用方的截止时间", req.URL.Path)
		}
		switch req.URL.Path {
		case "/cgi-bin/token":
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"access_token":"test-token","expires_in":7200}`)),
			}, nil
		case "/wxa/game/content_spam/msg_sec_check":
			<-req.Context().Done()
			return nil, req.Context().Err()
		default:
			t.Fatalf("意外的请求路径：%s", req.URL.Path)
			return nil, nil
		}
	})}

	_, err := checker.GameMsgSecCheckContext(ctx, &security.GameMsgSecCheckRequest{
		OpenID: "test-open-id", Scene: security.MsgSceneChat, Content: "测试超时",
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("期望 context.DeadlineExceeded，实际为 %v", err)
	}
}
