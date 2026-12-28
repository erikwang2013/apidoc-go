package uiapi

import (
	"net/http"
	"testing"

	"github.com/erikwang2013/apidoc-go/auth"
	"github.com/erikwang2013/apidoc-go/model"
)

func TestShareListHugePageIndexDoesNotOverflow(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, "POST", "/ui/v1/getApiShareList", `{"pageIndex":2305843009213693952}`, login(t, h))
	if rec.Code != http.StatusOK {
		t.Fatalf("huge page: %d %s", rec.Code, rec.Body.String())
	}
	data := decodeData(t, rec)
	if data["total"] != float64(0) || len(data["data"].([]any)) != 0 {
		t.Fatalf("page data: %+v", data)
	}
}

func TestMenusRejectsUnknownVersion(t *testing.T) {
	h := newHandlerWith(t, Options{
		Store: newMultiAppStore(),
		Auth:  auth.Config{Enable: true, Password: "pw", Secret: "secret"},
	})
	token := login(t, h)
	if rec := do(t, h, "POST", "/ui/v1/menus", `{"appKey":"b|v9"}`, token); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown version: want 404 got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := do(t, h, "POST", "/ui/v1/menus", `{"appKey":"b"}`, token); rec.Code != http.StatusOK {
		t.Fatalf("bare app key: want 200 got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSessionNamedAppTokenCannotAdminister(t *testing.T) {
	st := newStore()
	st.SetAppMeta("session", "Session")
	st.Register("GET", "/s", model.Doc{App: "session", Version: "v1", Controller: "s", Title: "S"})
	h := newHandlerWith(t, Options{
		Store:  st,
		Auth:   auth.Config{Enable: true, Password: "pw", Secret: "secret"},
		AppPWs: map[string]string{"session": "spw"},
	})
	token := loginApp(t, h, "session|v1", "spw")
	if scope, ok := auth.Verify("secret", token); !ok || scope != "app:session" {
		t.Fatalf("token scope: %q ok=%v", scope, ok)
	}
	if rec := do(t, h, "POST", "/ui/v1/getApiShareList", `{"pageIndex":1}`, token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("app token must not administer shares: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(t, h, "POST", "/ui/v1/menus", `{"appKey":"session|v1"}`, token); rec.Code != http.StatusOK {
		t.Fatalf("app token rejected for its own app: %d %s", rec.Code, rec.Body.String())
	}
}
