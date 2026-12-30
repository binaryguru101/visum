package contracttest

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTapeReplaySequence(t *testing.T) {
	files := fstest.MapFS{"trace.json": {Data: []byte(`[
 {"method":"POST","url":"https://example.test/items?a=1&b=2","request_json":{"id":3,"name":"test"},"status":201,"header":{"Location":"/items/3"},"json":{"id":3}},
 {"method":"GET","url":"https://example.test/items/3","status":200,"text":"ok"}
 ]`)}}
	tape := NewTape(LoadExchanges(t, files, "trace.json")...)
	req, err := http.NewRequest("POST", "https://example.test/items?b=2&a=1", strings.NewReader(`{"name":"test", "id":3}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "synthetic")
	first, err := tape.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(first.Body)
	first.Body.Close()
	if err != nil || first.StatusCode != 201 || first.Header.Get("Location") != "/items/3" || string(data) != `{"id":3}` {
		t.Fatalf("first response: %v %q %v", first, data, err)
	}
	if p := tape.Problems(); len(p) != 1 || !strings.Contains(p[0], "1 recorded") {
		t.Fatalf("unplayed: %v", p)
	}
	get, err := http.NewRequest("GET", "https://example.test/items/3", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tape.RoundTrip(get)
	if err != nil {
		t.Fatal(err)
	}
	data, err = io.ReadAll(second.Body)
	second.Body.Close()
	if err != nil || string(data) != "ok" || len(tape.Problems()) != 0 {
		t.Fatalf("second response: %q %v %v", data, err, tape.Problems())
	}
	if r := tape.Requests(); len(r) != 2 || r[0] != "POST "+req.URL.String() || r[1] != "GET "+get.URL.String() {
		t.Fatalf("history: %v", r)
	}
	sealed := tape.credentials()
	if len(sealed) != 1 || sealed[0] != "synthetic" {
		t.Fatal("expected one separately stored credential")
	}
	sealed[0] = "changed"
	if tape.credentials()[0] != "synthetic" {
		t.Fatal("credential slice was shared")
	}
	if _, err = tape.RoundTrip(get); !errors.Is(err, errOffTape) {
		t.Fatalf("extra request: %v", err)
	}
	if p := tape.Problems(); len(p) != 1 || !strings.Contains(p[0], "request 3") {
		t.Fatalf("extra request diagnostic: %v", p)
	}
}

func TestTapeMismatchDiagnostics(t *testing.T) {
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/a?q=1", "{}"}, {"POST", "/b?q=1", "{}"}, {"POST", "/a?q=2", "{}"}, {"POST", "/a?q=1", "null"},
	} {
		tape := NewTape(Exchange{Method: "POST", URL: "https://example.test/a?q=1", RequestJSON: []byte("{}")})
		req, err := http.NewRequest(tc.method, "https://example.test"+tc.path, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tape.RoundTrip(req); !errors.Is(err, errOffTape) {
			t.Errorf("%v: %v", tc, err)
		}
		if p := tape.Problems(); len(p) != 1 || !strings.Contains(p[0], "request 1:") {
			t.Errorf("%v: %v", tc, p)
		}
	}
}

func TestTapeTimeoutProperties(t *testing.T) {
	timeout := silence{}
	if !timeout.Timeout() || !timeout.Temporary() || timeout.Error() != "i/o timeout" {
		t.Fatal("unexpected timeout behavior")
	}
}
