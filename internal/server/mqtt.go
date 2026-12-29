package server

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
	"github.com/jackc/pgx/v5"
)

// The app announces its meters through MQTT discovery, so that Home Assistant
// creates a device for each of them. All messages are retained: the broker
// hands them to Home Assistant whenever it starts.

const (
	mqttTimeout = 5 * time.Second
	// discoveryPrefix is the default of Home Assistant.
	discoveryPrefix = "homeassistant"
	projectURL      = "https://github.com/derrobin154/VerbrauchsTracker"
)

type mqttSettings struct {
	Enabled  bool   `json:"enabled"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	TLS      bool   `json:"tls"`
	Username string `json:"username"`
	Password string `json:"password"`
	// Lang is the language of the names that appear in Home Assistant.
	Lang string `json:"lang"`
}

// mqttStored is what the database holds.
type mqttStored struct {
	mqttSettings
	// Instance keeps installations that share a broker apart.
	Instance string `json:"instance"`
}

func (v mqttStored) stateTopic(id string) string {
	return "verbrauchstracker/" + v.Instance + "/meters/" + id
}

func (v mqttStored) object(id string) string {
	return "verbrauchstracker_" + v.Instance + "_" + id
}

func (v mqttStored) configTopic(id string) string {
	return discoveryPrefix + "/device/" + v.object(id) + "/config"
}

func (v mqttStored) sameBroker(o mqttStored) bool {
	return v.Host == o.Host && v.Port == o.Port && v.Instance == o.Instance
}

func (v mqttStored) options(clientID string) *mqtt.ClientOptions {
	scheme := "tcp://"
	if v.TLS {
		scheme = "ssl://"
	}
	return mqtt.NewClientOptions().
		AddBroker(scheme + net.JoinHostPort(v.Host, strconv.Itoa(v.Port))).
		SetClientID(clientID).SetUsername(v.Username).SetPassword(v.Password).
		SetTLSConfig(&tls.Config{ServerName: v.Host, MinVersion: tls.VersionTLS12}).
		SetConnectTimeout(mqttTimeout).SetWriteTimeout(mqttTimeout).
		SetOrderMatters(false)
}

func (s *Server) loadMQTT(ctx context.Context) (mqttStored, error) {
	out := mqttStored{mqttSettings: mqttSettings{Port: 1883}}
	var raw []byte
	err := s.db.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'mqtt'`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

func writeMQTTSettings(w http.ResponseWriter, v mqttStored, connected bool) error {
	return writeJSON(w, http.StatusOK, map[string]any{
		"enabled": v.Enabled, "host": v.Host, "port": v.Port, "tls": v.TLS, "username": v.Username,
		"has_password": v.Password != "", "lang": v.Lang, "connected": connected,
	})
}

func (s *Server) getMQTTSettings(w http.ResponseWriter, r *http.Request) error {
	v, err := s.loadMQTT(r.Context())
	if err != nil {
		return err
	}
	return writeMQTTSettings(w, v, v.Enabled && s.mqtt.connected())
}

func (s *Server) putMQTTSettings(w http.ResponseWriter, r *http.Request) error {
	var in mqttStored
	if err := readJSON(w, r, &in.mqttSettings); err != nil {
		return err
	}
	password := in.Password // may begin or end with a space
	for _, f := range []struct {
		v     *string
		name  string
		limit int
	}{{&in.Host, "host", 255}, {&in.Username, "username", 200}, {&password, "password", 1000}} {
		if err := checkText(f.v, f.name, f.limit, false); err != nil {
			return err
		}
	}
	if in.Port == 0 {
		in.Port = 1883
	}
	if in.Port < 1 || in.Port > 65535 {
		return invalid("port must be between 1 and 65535.")
	}
	if strings.ContainsAny(in.Host, "/@ []") {
		return invalid("host must be a name or an IP address without a protocol.")
	}
	if in.Enabled && in.Host == "" {
		return invalid("host is required.")
	}
	if in.Lang != "de" {
		in.Lang = "en"
	}
	old, err := s.loadMQTT(r.Context())
	if err != nil {
		return err
	}
	if in.Username == "" {
		in.Password = ""
	} else if in.Password == "" {
		in.Password = old.Password
	}
	if in.Instance = old.Instance; in.Instance == "" {
		b := make([]byte, 4)
		rand.Read(b)
		in.Instance = hex.EncodeToString(b)
	}
	if in.Enabled {
		if err := tryMQTT(in); err != nil {
			slog.Warn("MQTT broker refused the connection", "error", err)
			if errors.Is(err, packets.ErrorRefusedBadUsernameOrPassword) || errors.Is(err, packets.ErrorRefusedNotAuthorised) {
				return apiError{Status: http.StatusBadRequest, Code: "mqtt_refused", Message: "The broker does not accept the username or password."}
			}
			return apiError{Status: http.StatusBadRequest, Code: "mqtt_unreachable", Message: "The broker could not be reached: " + err.Error()}
		}
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO settings (key, value) VALUES ('mqtt', $1)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, raw); err != nil {
		return err
	}
	return writeMQTTSettings(w, in, in.Enabled)
}

// tryMQTT connects once to find mistakes in the settings.
func tryMQTT(v mqttStored) error {
	c := mqtt.NewClient(v.options("vt-" + v.Instance + "-test").SetAutoReconnect(false))
	defer c.Disconnect(100)
	return wait(c.Connect())
}

func wait(t mqtt.Token) error {
	if !t.WaitTimeout(2 * mqttTimeout) {
		return errors.New("timeout")
	}
	return t.Error()
}

// mqttBridge keeps the broker up to date. Only RunMQTT uses the fields without
// a lock.
type mqttBridge struct {
	wake chan struct{}

	settings mqttStored
	client   mqtt.Client

	mu   sync.Mutex
	conn mqtt.Client // the same as client, for other goroutines
	// sent holds what the broker is known to have: the last payload per topic.
	sent map[string]string
	// known holds the meters for which the broker has messages, including
	// those left by an earlier run.
	known map[string]bool
}

// changed asks for an update without waiting for it.
func (b *mqttBridge) changed() {
	select {
	case b.wake <- struct{}{}:
	default: // one is already pending
	}
}

func (b *mqttBridge) connected() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conn != nil && b.conn.IsConnectionOpen()
}

// RunMQTT publishes the meters until the context ends.
func (s *Server) RunMQTT(ctx context.Context) {
	// Whether a reading is due changes without any request.
	tick := time.NewTicker(15 * time.Minute)
	defer tick.Stop()
	for {
		retry := time.Duration(0)
		if err := s.syncMQTT(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("MQTT update failed", "error", err)
			retry = 30 * time.Second
		}
		var again <-chan time.Time
		if retry > 0 {
			again = time.After(retry)
		}
		select {
		case <-ctx.Done():
			s.mqtt.disconnect()
			return
		case <-s.mqtt.wake:
		case <-tick.C:
		case <-again:
		}
	}
}

func (s *Server) syncMQTT(ctx context.Context) error {
	b := &s.mqtt
	v, err := s.loadMQTT(ctx)
	if err != nil {
		return err
	}
	if b.client != nil && v != b.settings {
		if (!v.Enabled || !v.sameBroker(b.settings)) && b.client.IsConnectionOpen() {
			// Otherwise the old broker would keep the meters forever.
			if err := b.publish(nil); err != nil {
				slog.Warn("meters could not be removed from the MQTT broker", "error", err)
			}
		}
		b.disconnect()
	}
	if !v.Enabled {
		return nil
	}
	if b.client == nil {
		b.connect(v)
	}
	if !b.client.IsConnectionOpen() {
		return nil // connecting wakes us up again
	}
	meters, err := s.loadMeters(ctx, 0)
	if err != nil {
		return err
	}
	messages := map[string]mqttMessages{}
	for _, m := range meters {
		if m.Archived {
			continue
		}
		id := strconv.FormatInt(m.ID, 10)
		if messages[id], err = s.mqttMessages(v, m); err != nil {
			return err
		}
	}
	return b.publish(messages)
}

func (b *mqttBridge) connect(v mqttStored) {
	o := v.options("vt-" + v.Instance).
		SetConnectRetry(true).SetConnectRetryInterval(30 * time.Second).SetMaxReconnectInterval(time.Minute)
	o.SetOnConnectHandler(func(c mqtt.Client) {
		slog.Info("connected to the MQTT broker", "host", v.Host)
		b.mu.Lock()
		// The broker may have lost its messages while we were away.
		clear(b.sent)
		b.mu.Unlock()
		// Finds meters that were deleted while there was no connection.
		c.Subscribe(v.stateTopic("+"), 1, func(_ mqtt.Client, m mqtt.Message) {
			if m.Retained() && len(m.Payload()) > 0 {
				b.found(strings.TrimPrefix(m.Topic(), v.stateTopic("")))
			}
		})
		b.changed()
	})
	o.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		slog.Warn("connection to the MQTT broker lost", "error", err)
	})
	b.settings, b.client = v, mqtt.NewClient(o)
	b.mu.Lock()
	b.conn, b.sent, b.known = b.client, map[string]string{}, map[string]bool{}
	b.mu.Unlock()
	b.client.Connect()
}

func (b *mqttBridge) found(id string) {
	b.mu.Lock()
	isNew := !b.known[id]
	b.known[id] = true
	b.mu.Unlock()
	if isNew {
		b.changed()
	}
}

func (b *mqttBridge) disconnect() {
	if b.client == nil {
		return
	}
	b.client.Disconnect(250)
	b.client = nil
	b.mu.Lock()
	b.conn = nil
	b.mu.Unlock()
}

type mqttMessages struct{ config, state string }

// publish brings the broker to exactly these meters.
func (b *mqttBridge) publish(meters map[string]mqttMessages) error {
	b.mu.Lock()
	var gone []string
	for id := range b.known {
		if _, ok := meters[id]; !ok {
			gone = append(gone, id)
		}
	}
	b.mu.Unlock()
	for _, id := range gone {
		// An empty message deletes the retained one, and with it the device.
		if err := errors.Join(b.send(b.settings.configTopic(id), ""), b.send(b.settings.stateTopic(id), "")); err != nil {
			return err
		}
		b.mu.Lock()
		delete(b.known, id)
		b.mu.Unlock()
	}
	for id, m := range meters {
		b.mu.Lock()
		b.known[id] = true
		b.mu.Unlock()
		if err := errors.Join(b.send(b.settings.configTopic(id), m.config), b.send(b.settings.stateTopic(id), m.state)); err != nil {
			return err
		}
	}
	return nil
}

func (b *mqttBridge) send(topic, payload string) error {
	b.mu.Lock()
	last, ok := b.sent[topic]
	b.mu.Unlock()
	if ok && last == payload {
		return nil
	}
	if err := wait(b.client.Publish(topic, 1, true, payload)); err != nil {
		return fmt.Errorf("publish to %s: %w", topic, err)
	}
	b.mu.Lock()
	b.sent[topic] = payload
	b.mu.Unlock()
	return nil
}

type mqttState struct {
	Reading     *float64 `json:"reading"`
	Total       *float64 `json:"total"`
	LastReading *string  `json:"last_reading"`
	NextDue     *string  `json:"next_due"`
	Due         string   `json:"due"`
}

func (s *Server) mqttMessages(v mqttStored, m *meter) (mqttMessages, error) {
	state := mqttState{Due: "OFF"}
	if m.Due {
		state.Due = "ON"
	}
	if m.LastReading != nil {
		total := m.total()
		state.Reading, state.Total = &m.LastReading.Value, &total
		state.LastReading, state.NextDue = &m.LastReading.Date, &m.NextDue
	}

	id := strconv.FormatInt(m.ID, 10)
	object := v.object(id)
	text := func(de, en string) string {
		if v.Lang == "de" {
			return de
		}
		return en
	}
	component := func(platform, key, name, icon string) map[string]any {
		return map[string]any{
			"platform": platform, "unique_id": object + "_" + key, "name": name, "icon": icon,
			"value_template": "{{ value_json." + key + " }}",
		}
	}
	class, unit := deviceClass(m.Kind, m.Unit)
	reading := component("sensor", "reading", text("Zählerstand", "Meter reading"), "mdi:counter")
	total := component("sensor", "total", text("Verbrauch gesamt", "Total consumption"), "mdi:sigma")
	for _, c := range []map[string]any{reading, total} {
		c["unit_of_measurement"] = unit
		if class != "" {
			c["device_class"] = class
		}
	}
	// Only the total goes into the statistics, because the reading jumps when
	// the meter is exchanged. "total" also copes with corrected readings,
	// which "total_increasing" would take for a new meter.
	total["state_class"] = "total"
	last := component("sensor", "last_reading", text("Letzte Ablesung", "Last reading"), "mdi:calendar-check")
	last["device_class"] = "date"
	next := component("sensor", "next_due", text("Nächste Ablesung", "Next reading"), "mdi:calendar-clock")
	next["device_class"] = "date"
	due := component("binary_sensor", "due", text("Ablesung fällig", "Reading due"), "mdi:bell-ring")

	device := map[string]any{"identifiers": []string{object}, "name": m.Name, "manufacturer": "VerbrauchsTracker"}
	if m.Serial != "" {
		device["serial_number"] = m.Serial
	}
	if s.cfg.BaseURL != "" {
		device["configuration_url"] = s.cfg.BaseURL + "/#/meters/" + id
	}
	config, err := json.Marshal(map[string]any{
		"device":      device,
		"origin":      map[string]any{"name": "VerbrauchsTracker", "sw_version": s.version, "support_url": projectURL},
		"state_topic": v.stateTopic(id),
		"components":  map[string]any{"reading": reading, "total": total, "last_reading": last, "next_due": next, "due": due},
	})
	if err != nil {
		return mqttMessages{}, err
	}
	raw, err := json.Marshal(state)
	return mqttMessages{string(config), string(raw)}, err
}

var (
	energyUnits = []string{"kWh", "Wh", "MWh", "GWh", "kJ", "MJ", "GJ"}
	volumeUnits = []string{"m³", "L", "ft³", "CCF"}
	unitAliases = map[string]string{"m3": "m³", "cbm": "m³", "qm³": "m³", "liter": "L", "litre": "L", "ft3": "ft³"}
)

// deviceClass finds the class that makes a sensor usable in the energy
// dashboard, and the unit in the spelling of Home Assistant. Units it does not
// know are passed on without a class, because it rejects wrong combinations.
func deviceClass(kind, unit string) (class, canonical string) {
	find := func(units []string) string {
		name := unit
		if alias, ok := unitAliases[strings.ToLower(unit)]; ok {
			name = alias
		}
		if i := slices.IndexFunc(units, func(u string) bool { return strings.EqualFold(u, name) }); i >= 0 {
			return units[i]
		}
		return ""
	}
	if u := find(energyUnits); u != "" {
		return "energy", u
	}
	if u := find(volumeUnits); u != "" && (kind == "gas" || kind == "water") {
		return kind, u
	}
	return "", unit
}
