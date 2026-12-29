package store

import (
	"encoding/json"
	"testing"

	"github.com/erikwang2013/apidoc-go/model"
)

func TestRegisterDedupeLaterWins(t *testing.T) {
	s := New("p")
	first := model.Doc{App: "a", Version: "v1", Title: "first", Sort: 2,
		Params: []model.Param{{Name: "id", In: "query", Type: "int"}}}
	s.Register("GET", "/users", first)
	s.Register("GET", "/users", model.Doc{App: "a", Version: "v1", Title: "second", Sort: 1})

	id := ActionID("a", "v1", "GET", "/users")
	a, ok := s.Action(id)
	if !ok || a.Title != "second" || a.Sort != 1 || len(a.Params) != 0 {
		t.Fatalf("dedupe failed: ok=%v action=%+v", ok, a)
	}
	// exactly one action in the tree
	apps := s.Menus()
	if len(apps) != 1 || len(apps[0].Versions[0].Controllers[0].Actions) != 1 {
		t.Fatalf("expected single action in tree, got %+v", apps)
	}
	// different app / method / url are distinct endpoints
	s.Register("GET", "/users", model.Doc{App: "b", Version: "v1", Title: "other"})
	s.Register("POST", "/users", model.Doc{App: "a", Version: "v1", Title: "create"})
	if _, ok := s.Action(ActionID("b", "v1", "GET", "/users")); !ok {
		t.Fatal("app b action missing")
	}
	if _, ok := s.Action(ActionID("a", "v1", "POST", "/users")); !ok {
		t.Fatal("POST action missing")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	s := New("p")
	s.SetAppMeta("a", "App A")
	s.Register("GET", "/users", model.Doc{App: "a", Version: "v1", Title: "list",
		Params: []model.Param{{Name: "id", In: "query", Type: "int"}}})
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var s2 Store
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatal(err)
	}
	id := ActionID("a", "v1", "GET", "/users")
	a, ok := s2.Action(id)
	if !ok || a.Title != "list" || len(a.Params) != 1 {
		t.Fatalf("round trip lost data: ok=%v action=%+v", ok, a)
	}
	// index rebuilt on load: dedupe still works afterwards
	s2.Register("GET", "/users", model.Doc{App: "a", Version: "v1", Title: "updated"})
	if a, _ := s2.Action(id); a.Title != "updated" {
		t.Fatalf("register after load failed: %+v", a)
	}
	if apps := s2.Menus(); len(apps[0].Versions[0].Controllers[0].Actions) != 1 {
		t.Fatal("round-trip store should still have one action")
	}
}

func TestRegisterProtocolNormalized(t *testing.T) {
	s := New("p")
	s.Register("PUBLISH", "mqtt://broker/topic", model.Doc{App: "a", Version: "v1", Protocol: "  MQTT  "})
	a, ok := s.Action(ActionID("a", "v1", "PUBLISH", "mqtt://broker/topic"))
	if !ok || a.Protocol != "mqtt" {
		t.Fatalf("explicit protocol not normalized: ok=%v action=%+v", ok, a)
	}
}

func TestDefaults(t *testing.T) {
	s := New("p")
	s.Register("GET", "/x", model.Doc{})
	a, ok := s.Action(ActionID("default", "v1", "GET", "/x"))
	if !ok || a.App != "default" || a.Version != "v1" || a.Controller != "default" {
		t.Fatalf("defaults not applied: ok=%v action=%+v", ok, a)
	}
}

func TestRegisterProtocolDefaultAndBackfill(t *testing.T) {
	s := New("p")
	s.Register("PUBLISH", "mqtt://broker/topic", model.Doc{App: "a", Version: "v1"})
	a, ok := s.Action(ActionID("a", "v1", "PUBLISH", "mqtt://broker/topic"))
	if !ok || a.Protocol != "mqtt" {
		t.Fatalf("protocol not inferred: ok=%v action=%+v", ok, a)
	}
	s.Register("CALL", "grpc://host/svc/m", model.Doc{App: "a", Version: "v1", Protocol: "custom"})
	b, _ := s.Action(ActionID("a", "v1", "CALL", "grpc://host/svc/m"))
	if b.Protocol != "custom" {
		t.Fatalf("explicit protocol lost: %+v", b)
	}
	s.Register("SEND", "webrtc://host/room", model.Doc{App: "a", Version: "v1", Protocol: "WebRTC DataChannel"})
	w, _ := s.Action(ActionID("a", "v1", "SEND", "webrtc://host/room"))
	if w.Protocol != "webrtc" {
		t.Fatalf("protocol alias not normalized: %+v", w)
	}

	// Old serialized data has no protocol field: loading must backfill.
	p := &model.Project{Name: "p", Apps: []*model.App{{
		Key: "a", Versions: []*model.Version{{Name: "v1", Controllers: []*model.Controller{{
			Name: "c", Actions: []*model.Action{{
				ID: "legacy", App: "a", Version: "v1", Controller: "c",
				Method: "GET", URL: "/legacy",
			}},
		}}}},
	}}}
	bts, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var loaded Store
	if err := json.Unmarshal(bts, &loaded); err != nil {
		t.Fatal(err)
	}
	c, ok := loaded.Action("legacy")
	if !ok || c.Protocol != "http" {
		t.Fatalf("backfill failed: ok=%v action=%+v", ok, c)
	}
}

func TestRegisterCopiesDefinitions(t *testing.T) {
	s := New("p")
	s.Register("GET", "/users", model.Doc{App: "a", Version: "v1",
		Definitions: []model.Definition{{File: "json-schema/user.json", Format: "json-schema"}}})
	a, ok := s.Action(ActionID("a", "v1", "GET", "/users"))
	if !ok || len(a.Definitions) != 1 || a.Definitions[0].File != "json-schema/user.json" {
		t.Fatalf("definitions dropped: ok=%v action=%+v", ok, a)
	}
	// The definition inputs must survive the JSON persistence round-trip.
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var s2 Store
	if err := json.Unmarshal(b, &s2); err != nil {
		t.Fatal(err)
	}
	a, ok = s2.Action(ActionID("a", "v1", "GET", "/users"))
	if !ok || len(a.Definitions) != 1 {
		t.Fatalf("definitions lost on round-trip: ok=%v action=%+v", ok, a)
	}
}

func TestRegisterMovesActionBetweenControllers(t *testing.T) {
	s := New("p")
	s.Register("GET", "/users", model.Doc{App: "a", Version: "v1", Controller: "old", Title: "first"})
	s.Register("GET", "/users", model.Doc{App: "a", Version: "v1", Controller: "new", Title: "second"})
	id := ActionID("a", "v1", "GET", "/users")
	if a, _ := s.Action(id); a.Title != "second" || a.Controller != "new" {
		t.Fatalf("action not updated: %+v", a)
	}
	controllers := s.Menus()[0].Versions[0].Controllers
	if len(controllers) != 1 || controllers[0].Name != "new" ||
		len(controllers[0].Actions) != 1 || controllers[0].Actions[0].ID != id {
		t.Fatalf("controller tree wrong: %+v", controllers)
	}
}

func TestUnmarshalJSONSkipsNilNodes(t *testing.T) {
	var s Store
	raw := `{"name":"p","apps":[null,{"key":"a","versions":[null,{"name":"v1","controllers":[null,{"name":"c","actions":[null,{"id":"x","app":"a","version":"v1","controller":"c","method":"GET","url":"/x"}]}]}]}]}`
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatal(err)
	}
	a, ok := s.Action("x")
	if !ok || a.Protocol != "http" {
		t.Fatalf("action after nil-tolerant load: ok=%v action=%+v", ok, a)
	}
	apps := s.Menus()
	if len(apps) != 1 || apps[0] == nil || len(apps[0].Versions) != 1 ||
		len(apps[0].Versions[0].Controllers) != 1 ||
		len(apps[0].Versions[0].Controllers[0].Actions) != 1 {
		t.Fatalf("nil nodes left in tree: %+v", apps)
	}
	if p, err := s.Project(); err != nil || len(p.Apps) != 1 || len(p.Apps[0].Versions) != 1 {
		t.Fatalf("project after nil-tolerant load: %v %+v", err, p)
	}
}
