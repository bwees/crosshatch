package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"crosshatch/internal/config"
	"crosshatch/internal/database/models"
	"crosshatch/internal/dtos"
	"crosshatch/internal/services"

	"github.com/bwees/gusset"
	"github.com/bwees/gusset/gussettest"
	"github.com/gorilla/websocket"
)

const (
	serial   = "01P00A000000001"
	deviceID = "phone"
	password = "correct horse"
)

type fakeGo2RTC struct {
	mu      sync.Mutex
	streams map[string]string
}

func (f *fakeGo2RTC) names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Sorted(maps.Keys(f.streams))
}

func (f *fakeGo2RTC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.URL.Path == "/api/ws":
		conn, err := new(websocket.Upgrader).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.WriteMessage(websocket.BinaryMessage, []byte(r.URL.Query().Get("src")))
	case r.Method == http.MethodGet:
		out := map[string]dtos.Go2RTCStream{}
		for name, src := range f.streams {
			out[name] = dtos.Go2RTCStream{Producers: []dtos.Go2RTCProducer{{URL: src}}}
		}
		_ = json.NewEncoder(w).Encode(out)
	case r.Method == http.MethodDelete:
		delete(f.streams, strings.TrimPrefix(r.URL.Path, "/api/streams/"))
	default:
		f.streams[r.URL.Query().Get("name")] = r.URL.Query().Get("src")
	}
}

func start(t *testing.T) (*gussettest.App, *fakeGo2RTC) {
	t.Helper()
	t.Parallel()
	camera := &fakeGo2RTC{streams: map[string]string{}}
	server := httptest.NewServer(camera)
	t.Cleanup(server.Close)
	api, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	ws := *api
	ws.Scheme = "ws"
	return gussettest.New(t, New, gussettest.Options[config.Config]{Config: func(c *config.Config) {
		c.DataDir = t.TempDir()
		c.Go2RTC = config.Go2RTC{APIURL: *api, WSURL: ws}
	}}), camera
}

func admin(a *gussettest.App) *gussettest.Client {
	browser := a.Visitor()
	browser.Post[dtos.UserDto]("/auth/setup", dtos.CreateUserDto{Username: "ann", Password: password})
	return browser
}

func report(a *gussettest.App, state string) {
	a.Get[*services.PrinterService]().UpdateStatus(serial, &dtos.BambuPrintState{GcodeState: state})
}

func TestSignIn(t *testing.T) {
	a, _ := start(t)
	browser := a.Visitor()

	if !browser.Get[dtos.SetupStatusDto]("/auth/setup", nil).SetupRequired {
		t.Error("a new installation needs a setup")
	}
	browser.Fails("unauthorized", "GET", "/auth/me", nil)

	ann := browser.Post[dtos.UserDto]("/auth/setup", dtos.CreateUserDto{Username: "ann", Password: password})
	if got := browser.Get[dtos.UserDto]("/auth/me", nil); got != ann || !got.IsAdmin {
		t.Errorf("the signed-in user is %+v, want the admin %+v", got, ann)
	}
	browser.Fails("conflict", "POST", "/auth/setup", dtos.CreateUserDto{Username: "eve", Password: password})

	browser.Post[gusset.None]("/auth/logout", nil)
	browser.Fails("unauthorized", "GET", "/auth/me", nil)
	browser.Fails("unauthorized", "POST", "/auth/login", dtos.LoginDto{Username: "ann", Password: "wrong"})

	browser.Post[dtos.UserDto]("/auth/login", dtos.LoginDto{Username: "ann", Password: password})
	a.Advance(services.SessionDuration + time.Second)
	browser.Fails("unauthorized", "GET", "/auth/me", nil)
}

func TestOnlyAnAdminManagesUsers(t *testing.T) {
	a, _ := start(t)
	ann, bob := admin(a), a.Visitor()

	created := ann.Post[dtos.UserDto]("/users", dtos.CreateUserDto{Username: "bob", Password: password})
	bob.Post[dtos.UserDto]("/auth/login", dtos.LoginDto{Username: "bob", Password: password})
	bob.Fails("permission_missing", "GET", "/users", nil)

	self := ann.Get[dtos.UserDto]("/auth/me", nil)
	ann.Fails("conflict", "DELETE", "/users/{id}", dtos.DeleteUserDto{ID: self.ID})
	ann.Delete[gusset.None]("/users/{id}", dtos.DeleteUserDto{ID: created.ID})
	bob.Fails("unauthorized", "GET", "/auth/me", nil)
	if got := ann.Get[[]dtos.UserDto]("/users", nil); !slices.Equal(got, []dtos.UserDto{self}) {
		t.Errorf("users: %+v", got)
	}
}

func TestPrinterHasACameraStream(t *testing.T) {
	a, camera := start(t)
	ann := admin(a)
	byPath := dtos.PrinterPathDto{Serial: serial}

	ann.Fails("not_found", "POST", "/printer/{serial}/pause", byPath)
	ann.Put[models.Printer]("/printer", dtos.CreatePrinterDto{Serial: serial, Name: "P1S", HostIP: "127.0.0.1", AccessCode: "1234"})
	if got := camera.names(); !slices.Equal(got, []string{serial}) {
		t.Errorf("camera streams: %v", got)
	}

	name := "Garage"
	if got := ann.Patch[models.Printer]("/printer/{serial}", dtos.UpdatePrinterDto{PrinterPathDto: byPath, Name: &name}); got.Name != name || got.AccessCode != "1234" {
		t.Errorf("updated printer: %+v", got)
	}

	ann.Delete[gusset.None]("/printer/{serial}", byPath)
	if got := camera.names(); len(got) != 0 {
		t.Errorf("camera streams after the delete: %v", got)
	}
}

func TestLiveStatus(t *testing.T) {
	a, _ := start(t)
	ann := admin(a)
	ann.Fails("not_found", "GET", "/printer/{serial}/status", dtos.PrinterPathDto{Serial: serial})
	report(a, dtos.GcodeRunning)

	screen := ann.Live("/ws")
	screen.Emit[gusset.None]("printer.replay", nil)
	report(a, dtos.GcodeFinish)
	a.Settle()

	var states []string
	for _, status := range screen.Events[dtos.PrinterStatusEventDto]("printer.status") {
		states = append(states, status.Serial+" "+status.State)
	}
	if want := []string{serial + " " + dtos.GcodeRunning, serial + " " + dtos.GcodeFinish}; !slices.Equal(states, want) {
		t.Errorf("live states %v, want %v", states, want)
	}
}

func TestPushWhenAPrintCompletes(t *testing.T) {
	a, _ := start(t)
	ann := admin(a)

	answers := make(chan int, 2)
	answers <- http.StatusCreated
	answers <- http.StatusGone
	push := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(<-answers) }))
	t.Cleanup(push.Close)
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ann.Post[gusset.None]("/notifications/subscribe", dtos.PushSubscriptionDto{
		DeviceId: deviceID,
		Endpoint: push.URL,
		P256dh:   base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	})
	path := dtos.NotificationSettingsPathDto{DeviceId: deviceID, Serial: serial}
	settings := dtos.NotificationSettingsDto{Enabled: true, NotifyComplete: true}
	ann.Put[dtos.NotificationSettingsDto]("/notifications/settings/{deviceId}/{serial}", dtos.UpdateNotificationSettingsDto{NotificationSettingsPathDto: path, NotificationSettingsDto: settings})
	if got := ann.Get[dtos.NotificationSettingsDto]("/notifications/settings/{deviceId}/{serial}", path); got != settings {
		t.Errorf("settings: %+v", got)
	}

	report(a, dtos.GcodeRunning)
	report(a, dtos.GcodeFinish)
	a.Settle()
	if len(answers) != 1 {
		t.Fatalf("%d answers left, want one push", len(answers))
	}

	test := dtos.TestNotificationDto{DeviceId: deviceID, Serial: serial}
	ann.Post[gusset.None]("/notifications/test", test)
	a.Settle()
	ann.Fails("not_found", "POST", "/notifications/test", test)
}

func TestCameraProxy(t *testing.T) {
	a, _ := start(t)
	login := a.Visitor().Do("POST", "/auth/setup", dtos.CreateUserDto{Username: "ann", Password: password})
	address := strings.Replace(a.URL(), "http", "ws", 1) + "/api/go2rtc?src=" + serial
	signedIn := http.Header{"Cookie": {login.Header().Get("Set-Cookie")}}
	otherSite := http.Header{"Cookie": signedIn["Cookie"], "Origin": {"https://evil.example"}}

	conn, _, err := websocket.DefaultDialer.Dial(address, signedIn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if kind, frame, err := conn.ReadMessage(); err != nil || kind != websocket.BinaryMessage || string(frame) != serial {
		t.Errorf("frame %q of type %d, error %v", frame, kind, err)
	}

	for header, want := range map[*http.Header]int{{}: http.StatusUnauthorized, &otherSite: http.StatusForbidden} {
		_, refused, err := websocket.DefaultDialer.Dial(address, *header)
		if err == nil || refused.StatusCode != want {
			t.Errorf("header %v: response %v, want %d", *header, refused, want)
		}
	}
}
