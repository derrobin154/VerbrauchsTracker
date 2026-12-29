package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	broker "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

func newBroker(t *testing.T) int {
	t.Helper()
	b := broker.New(&broker.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err := b.AddHook(new(auth.Hook), &auth.Options{Ledger: &auth.Ledger{
		Auth: auth.AuthRules{{Username: "vt", Password: "secret", Allow: true}},
	}}); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AddListener(listeners.NewNet("test", l)); err != nil {
		t.Fatal(err)
	}
	if err := b.Serve(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	return l.Addr().(*net.TCPAddr).Port
}

// watcher sees what Home Assistant would see: the last message of each topic.
type watcher struct {
	mu       sync.Mutex
	messages map[string]string
}

func watch(t *testing.T, port int) *watcher {
	t.Helper()
	w := &watcher{messages: map[string]string{}}
	v := mqttStored{mqttSettings: mqttSettings{Host: "127.0.0.1", Port: port, Username: "vt", Password: "secret"}}
	c := mqtt.NewClient(v.options("watcher").SetOrderMatters(true))
	if err := wait(c.Connect()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Disconnect(0) })
	if err := wait(c.Subscribe("#", 1, func(_ mqtt.Client, m mqtt.Message) {
		w.mu.Lock()
		defer w.mu.Unlock()
		if len(m.Payload()) == 0 {
			delete(w.messages, m.Topic())
		} else {
			w.messages[m.Topic()] = string(m.Payload())
		}
	})); err != nil {
		t.Fatal(err)
	}
	return w
}

// under returns the messages whose topic begins with prefix.
func (w *watcher) under(prefix string) map[string]string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := map[string]string{}
	for topic, payload := range w.messages {
		if strings.HasPrefix(topic, prefix) {
			out[topic] = payload
		}
	}
	return out
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout: %s", what)
}

func TestMQTT(t *testing.T) {
	a := newApp(t)
	port := newBroker(t)
	seen := watch(t, port)
	start := func() (stop func()) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { a.server.RunMQTT(ctx); close(done) }()
		return func() { cancel(); <-done }
	}
	stop := start()
	defer func() { stop() }()

	const settings = "/api/v1/settings/mqtt"
	c := a.admin()
	in := object{"enabled": true, "host": "127.0.0.1", "port": port, "username": "vt", "password": "wrong", "lang": "de"}
	c.wantCode(400, "mqtt_refused", "PUT", settings, in)
	in["port"] = 1
	c.wantCode(400, "mqtt_unreachable", "PUT", settings, in)
	in["host"] = "mqtt://127.0.0.1"
	c.wantCode(400, "invalid", "PUT", settings, in)
	in["host"], in["port"], in["password"] = "127.0.0.1", port, "secret"

	m := c.meter()
	c.reading(m, "2026-01-01", 1000)
	got := c.want(200, "PUT", settings, in).(object)
	if got["has_password"] != true || got["password"] != nil {
		t.Errorf("settings: %v", got)
	}

	state := func() string {
		for _, v := range seen.under("verbrauchstracker/") {
			return v
		}
		return ""
	}
	eventually(t, "first state", func() bool {
		return state() == `{"reading":1000,"total":1000,"last_reading":"2026-01-01","next_due":"2026-02-01","due":"ON"}`
	})
	configs := seen.under("homeassistant/device/")
	if len(configs) != 1 {
		t.Fatalf("configs: %v", configs)
	}
	for _, raw := range configs {
		var config struct {
			Device     struct{ Name string }
			StateTopic string `json:"state_topic"`
			Components map[string]map[string]any
		}
		if err := json.Unmarshal([]byte(raw), &config); err != nil {
			t.Fatal(err)
		}
		total := config.Components["total"]
		if config.Device.Name != "Strom Haus" || len(seen.under(config.StateTopic)) != 1 || total["device_class"] != "energy" ||
			total["state_class"] != "total" || total["name"] != "Verbrauch gesamt" || config.Components["reading"]["state_class"] != nil {
			t.Errorf("config: %s", raw)
		}
	}

	// After an exchange the total goes on where the old meter stopped.
	c.want(201, "POST", m+"/readings", object{"date": "2026-02-01", "value": 1100, "new_start": 50})
	c.reading(m, "2026-03-01", 80)
	eventually(t, "state after the exchange", func() bool {
		return strings.HasPrefix(state(), `{"reading":80,"total":1130,`) && strings.HasSuffix(state(), `"due":"OFF"}`)
	})

	// Without a password in the request the stored one is used.
	in["password"] = ""
	c.want(200, "PUT", settings, in)
	eventually(t, "connection", func() bool { return c.want(200, "GET", settings, nil).(object)["connected"] == true })

	count := func() int {
		return len(seen.under(""))
	}
	second := c.meter()
	eventually(t, "second meter", func() bool { return count() == 4 })
	archived := object{"name": "Strom Haus", "kind": "electricity", "unit": "kWh", "interval": "monthly", "archived": true}
	c.want(200, "PUT", second, archived)
	eventually(t, "archived meter to vanish", func() bool { return count() == 2 })

	// A meter that was deleted without a connection vanishes later on.
	stop()
	c.want(204, "DELETE", m, nil)
	if count() != 2 {
		t.Fatal("the messages must outlive the connection")
	}
	stop = start()
	eventually(t, "deleted meter to vanish", func() bool { return count() == 0 })

	archived["archived"] = false
	c.want(200, "PUT", second, archived)
	eventually(t, "meter to come back", func() bool { return count() == 2 })
	in["enabled"] = false
	c.want(200, "PUT", settings, in)
	eventually(t, "cleanup after disabling", func() bool { return count() == 0 })
	if c.want(200, "GET", settings, nil).(object)["connected"] != false {
		t.Error("still connected")
	}
}

func TestDeviceClass(t *testing.T) {
	for _, c := range [][4]string{
		{"electricity", "kWh", "energy", "kWh"}, {"heat", "MWh", "energy", "MWh"}, {"gas", "kwh", "energy", "kWh"},
		{"gas", "m³", "gas", "m³"}, {"water", "m3", "water", "m³"}, {"water", "Liter", "water", "L"},
		{"heat", "m³", "", "m³"}, {"Pellets", "kg", "", "kg"}, {"electricity", "m³", "", "m³"},
	} {
		if class, unit := deviceClass(c[0], c[1]); class != c[2] || unit != c[3] {
			t.Errorf("%s in %s: %q %q", c[0], c[1], class, unit)
		}
	}
}
