package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"go-infra/pkg/constants"
	"go-infra/services/user-service/internal/common"
)

// 集成测试：假定 user-service 已在本机 8000 端口运行（见 cmd/main.go）。
// 仅通过 HTTP 调用 Gin 接口，不连库、不改库、不实例化 router。
// 可通过环境变量 USER_SERVICE_BASE_URL 覆盖基址，默认 http://127.0.0.1:8000

const defaultServiceBase = "http://127.0.0.1:8000"

type apiResp struct {
	Code   int             `json:"code"`
	ErrMsg string          `json:"err_msg"`
	Data   json.RawMessage `json:"data"`
}

func serviceBase() string {
	if u := os.Getenv("USER_SERVICE_BASE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return defaultServiceBase
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func requireRunningServer(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, serviceBase()+"/admin/get_user_outline", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := httpClient().Do(req)
	if err != nil {
		t.Skipf("请在 8000 端口启动服务后再跑测试: %v（基址 %s）", err, serviceBase())
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Skipf("服务未就绪 http=%d（基址 %s）", resp.StatusCode, serviceBase())
	}
}

func doJSON(t *testing.T, method, path string, form url.Values, headers map[string]string) (int, apiResp) {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, serviceBase()+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out apiResp
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s %s status=%d body=%s", method, path, resp.StatusCode, string(raw))
	}
	return resp.StatusCode, out
}

func userIDByNickname(t *testing.T, nickname string) string {
	t.Helper()
	for page := 0; page < 20; page++ {
		path := fmt.Sprintf("/admin/get_user_list?page=%d&page_size=50", page)
		code, resp := doJSON(t, http.MethodGet, path, nil, nil)
		if code != http.StatusOK || resp.Code != constants.SUCCESS {
			t.Fatalf("get_user_list http=%d code=%d", code, resp.Code)
		}
		var ul common.UserList
		if err := json.Unmarshal(resp.Data, &ul); err != nil {
			t.Fatal(err)
		}
		for _, u := range ul.Users {
			if u.Nickname == nickname {
				return u.UserId
			}
		}
		if len(ul.Users) == 0 || int64((page+1)*ul.PageSize) >= ul.Total {
			break
		}
	}
	t.Fatalf("nickname %q not found in user list", nickname)
	return ""
}

func TestLive_App_UserInfo_Unauthorized(t *testing.T) {
	requireRunningServer(t)
	code, resp := doJSON(t, http.MethodGet, "/app/user_info", nil, nil)
	if code != http.StatusUnauthorized || resp.Code != constants.UNAUTHORIZED {
		t.Fatalf("http=%d code=%d", code, resp.Code)
	}
}

func TestLive_App_CreateUser_InvalidParam(t *testing.T) {
	requireRunningServer(t)
	form := url.Values{"nickname": {""}, "password": {""}, "email": {""}}
	code, resp := doJSON(t, http.MethodPost, "/app/create_user", form, nil)
	if code != http.StatusBadRequest || resp.Code != constants.INVALID_PARAM {
		t.Fatalf("http=%d code=%d", code, resp.Code)
	}
}

func TestLive_App_Normal_CreateLoginEdit(t *testing.T) {
	requireRunningServer(t)
	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	nick, email, pass := "u_"+ts, "u_"+ts+"@ex.com", "Passw0rd!"

	code, resp := doJSON(t, http.MethodPost, "/app/create_user", url.Values{
		"nickname": {nick}, "password": {pass}, "email": {email},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("create http=%d code=%d msg=%s", code, resp.Code, resp.ErrMsg)
	}

	uid := userIDByNickname(t, nick)
	hdr := map[string]string{constants.USER_ID_HEADER: uid}

	code, resp = doJSON(t, http.MethodGet, "/app/user_info", nil, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("user_info http=%d code=%d", code, resp.Code)
	}

	code, resp = doJSON(t, http.MethodPost, "/app/set_user_description", url.Values{"description": {"签名一"}}, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("description http=%d code=%d", code, resp.Code)
	}
	code, resp = doJSON(t, http.MethodPost, "/app/set_user_school", url.Values{"school": {"学校A"}}, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("school http=%d code=%d", code, resp.Code)
	}
	code, resp = doJSON(t, http.MethodPost, "/app/set_user_major", url.Values{"major": {"专业B"}}, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("major http=%d code=%d", code, resp.Code)
	}

	// 编辑：覆盖资料后再次查询
	code, resp = doJSON(t, http.MethodPost, "/app/set_user_description", url.Values{"description": {"签名二"}}, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("description edit http=%d code=%d", code, resp.Code)
	}
	code, resp = doJSON(t, http.MethodGet, "/app/user_info", nil, hdr)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("user_info after edit http=%d code=%d", code, resp.Code)
	}
	var info common.UserInfo
	if err := json.Unmarshal(resp.Data, &info); err != nil {
		t.Fatal(err)
	}
	if info.Description == nil || *info.Description != "签名二" {
		t.Fatalf("description want 签名二 got %#v", info.Description)
	}

	form := url.Values{"nickname": {nick}, "password": {"wrong"}}
	code, resp = doJSON(t, http.MethodPost, "/app/login_by_nickname", form, nil)
	if code != http.StatusOK || resp.Code != constants.PASSWORD_INCORRECT {
		t.Fatalf("login wrong http=%d code=%d", code, resp.Code)
	}

	form = url.Values{"nickname": {nick}, "password": {pass}}
	code, resp = doJSON(t, http.MethodPost, "/app/login_by_nickname", form, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("login nick http=%d code=%d", code, resp.Code)
	}
	var token string
	if err := json.Unmarshal(resp.Data, &token); err != nil || token == "" {
		t.Fatalf("token missing: %v", err)
	}

	form = url.Values{"email": {email}, "password": {pass}}
	code, resp = doJSON(t, http.MethodPost, "/app/login_by_email", form, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("login email http=%d code=%d", code, resp.Code)
	}
}

func TestLive_App_Login_InvalidParam(t *testing.T) {
	requireRunningServer(t)
	form := url.Values{"nickname": {""}, "password": {""}}
	code, resp := doJSON(t, http.MethodPost, "/app/login_by_nickname", form, nil)
	if code != http.StatusBadRequest || resp.Code != constants.INVALID_PARAM {
		t.Fatalf("http=%d code=%d", code, resp.Code)
	}
}

func TestLive_App_Profile_InvalidParam(t *testing.T) {
	requireRunningServer(t)
	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	nick, email, pass := "pf_"+ts, "pf_"+ts+"@ex.com", "Passw0rd!"
	code, resp := doJSON(t, http.MethodPost, "/app/create_user", url.Values{
		"nickname": {nick}, "password": {pass}, "email": {email},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("create http=%d code=%d", code, resp.Code)
	}
	hdr := map[string]string{constants.USER_ID_HEADER: userIDByNickname(t, nick)}
	code, resp = doJSON(t, http.MethodPost, "/app/set_user_description", url.Values{"description": {""}}, hdr)
	if code != http.StatusBadRequest || resp.Code != constants.INVALID_PARAM {
		t.Fatalf("empty description http=%d code=%d", code, resp.Code)
	}
}

func TestLive_App_CreateUser_DuplicateEmail(t *testing.T) {
	requireRunningServer(t)
	email := fmt.Sprintf("dup_%d@ex.com", time.Now().UnixNano())
	pass := "Passw0rd!"
	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	code, resp := doJSON(t, http.MethodPost, "/app/create_user", url.Values{
		"nickname": {"dup1_" + ts}, "password": {pass}, "email": {email},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("first create code=%d msg=%s", resp.Code, resp.ErrMsg)
	}
	code, resp = doJSON(t, http.MethodPost, "/app/create_user", url.Values{
		"nickname": {"dup2_" + ts}, "password": {pass}, "email": {email},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.EMAIL_EXISTS {
		t.Fatalf("dup email http=%d code=%d", code, resp.Code)
	}
}

func TestLive_Admin_Outline_List_Create(t *testing.T) {
	requireRunningServer(t)

	code, resp := doJSON(t, http.MethodGet, "/admin/get_user_outline", nil, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("outline http=%d code=%d", code, resp.Code)
	}

	req, err := http.NewRequest(http.MethodGet, serviceBase()+"/admin/get_user_list", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := httpClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("list invalid http=%d body=%s", res.StatusCode, string(raw))
	}
	if !bytes.Contains(raw, []byte(fmt.Sprintf(`"code":%d`, constants.INVALID_PARAM))) {
		t.Fatalf("body=%s", string(raw))
	}

	code, resp = doJSON(t, http.MethodGet, "/admin/get_user_list?page=0&page_size=5", nil, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("list http=%d code=%d", code, resp.Code)
	}

	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	code, resp = doJSON(t, http.MethodPost, "/admin/create_user_admin", url.Values{
		"nickname": {"admin_" + ts},
		"password": {"Passw0rd!"},
		"email":    {"admin_" + ts + "@ex.com"},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("create admin http=%d code=%d msg=%s", code, resp.Code, resp.ErrMsg)
	}
}

func TestLive_Admin_Login_NormalAndWrongPassword(t *testing.T) {
	requireRunningServer(t)
	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	nick, pass := "adm_"+ts, "Passw0rd!"
	email := "adm_" + ts + "@ex.com"
	code, resp := doJSON(t, http.MethodPost, "/admin/create_user_admin", url.Values{
		"nickname": {nick}, "password": {pass}, "email": {email},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("create admin http=%d code=%d msg=%s", code, resp.Code, resp.ErrMsg)
	}

	code, resp = doJSON(t, http.MethodPost, "/admin/login_by_nickname", url.Values{
		"nickname": {nick}, "password": {"bad"},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.PASSWORD_INCORRECT {
		t.Fatalf("admin wrong pass http=%d code=%d", code, resp.Code)
	}

	code, resp = doJSON(t, http.MethodPost, "/admin/login_by_nickname", url.Values{
		"nickname": {nick}, "password": {pass},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("admin login nick http=%d code=%d", code, resp.Code)
	}

	code, resp = doJSON(t, http.MethodPost, "/admin/login_by_email", url.Values{
		"email": {email}, "password": {pass},
	}, nil)
	if code != http.StatusOK || resp.Code != constants.SUCCESS {
		t.Fatalf("admin login email http=%d code=%d", code, resp.Code)
	}
}
