package v2

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

// listenerV2TestAPI imitates the v2 and v3 listener endpoints. Like the real API,
// timeouts are only accepted and returned by v3.
type listenerV2TestAPI struct {
	mu       sync.Mutex
	timeouts map[string]interface{}
	v3Puts   []map[string]interface{}
}

func (a *listenerV2TestAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	const v2Listener = `{"listener":{"id":"listener","name":"listener_1","protocol":"HTTP","protocol_port":8080,
		"admin_state_up":true,"loadbalancers":[{"id":"lb"}]}}`

	switch r.Method + " " + r.URL.Path {
	case "GET /v2.0/lbaas/loadbalancers/lb":
		_, _ = fmt.Fprint(w, `{"loadbalancer":{"id":"lb","provisioning_status":"ACTIVE"}}`)
	case "POST /v2.0/lbaas/listeners":
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprint(w, v2Listener)
	case "GET /v2.0/lbaas/listeners/listener", "PUT /v2.0/lbaas/listeners/listener":
		_, _ = fmt.Fprint(w, v2Listener)
	case "GET /v2.0//listeners/listener/tags":
		_, _ = fmt.Fprint(w, `{"tags":[]}`)
	case "PUT /v3/project/elb/listeners/listener":
		var body map[string]map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.v3Puts = append(a.v3Puts, body["listener"])
		for key, value := range body["listener"] {
			a.timeouts[key] = value
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"listener": a.timeouts})
	case "GET /v3/project/elb/listeners/listener":
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"listener": a.timeouts})
	default:
		http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusNotImplemented)
	}
}

func newListenerV2TestAPI(t *testing.T) (*listenerV2TestAPI, *cfg.Config) {
	t.Helper()
	api := &listenerV2TestAPI{timeouts: map[string]interface{}{
		"id": "listener", "keepalive_timeout": 60, "client_timeout": 60, "member_timeout": 60,
	}}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	return api, &cfg.Config{
		Region: "eu-de",
		HwClient: &golangsdk.ProviderClient{
			EndpointLocator: func(opts golangsdk.EndpointOpts) (string, error) {
				if opts.Type == "elbv3" {
					return server.URL + "/v3/project/", nil
				}
				return server.URL + "/", nil
			},
		},
	}
}

func applyListenerV2(t *testing.T, config *cfg.Config, state *terraform.InstanceState, extra map[string]interface{}) *terraform.InstanceState {
	t.Helper()
	raw := map[string]interface{}{
		"name": "listener_1", "protocol": "HTTP", "protocol_port": 8080, "loadbalancer_id": "lb",
	}
	for key, value := range extra {
		raw[key] = value
	}
	r := ResourceListenerV2()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), config)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		return state
	}
	newState, diags := r.Apply(context.Background(), state, diff, config)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return newState
}

func checkListenerV2Timeouts(t *testing.T, state *terraform.InstanceState, keepAlive, client, member string) {
	t.Helper()
	for key, expected := range map[string]string{
		"keep_alive_timeout": keepAlive, "client_timeout": client, "member_timeout": member,
	} {
		if actual := state.Attributes[key]; actual != expected {
			t.Errorf("%s: got %q, want %q", key, actual, expected)
		}
	}
}

func TestListenerV2TimeoutsCreateAndUpdate(t *testing.T) {
	t.Parallel()
	api, config := newListenerV2TestAPI(t)

	state := applyListenerV2(t, config, nil, map[string]interface{}{
		"keep_alive_timeout": 120, "client_timeout": 90, "member_timeout": 200,
	})
	checkListenerV2Timeouts(t, state, "120", "90", "200")

	state = applyListenerV2(t, config, state, map[string]interface{}{
		"keep_alive_timeout": 120, "client_timeout": 90, "member_timeout": 300,
	})
	checkListenerV2Timeouts(t, state, "120", "90", "300")

	expected := []map[string]interface{}{
		{"keepalive_timeout": float64(120), "client_timeout": float64(90), "member_timeout": float64(200)},
		{"member_timeout": float64(300)},
	}
	if !reflect.DeepEqual(api.v3Puts, expected) {
		t.Errorf("unexpected v3 updates: got %v, want %v", api.v3Puts, expected)
	}
}

func TestListenerV2TimeoutsNotConfigured(t *testing.T) {
	t.Parallel()
	api, config := newListenerV2TestAPI(t)

	state := applyListenerV2(t, config, nil, nil)
	checkListenerV2Timeouts(t, state, "60", "60", "60")
	if len(api.v3Puts) != 0 {
		t.Errorf("unconfigured timeouts must not be sent: %v", api.v3Puts)
	}
}

func TestListenerV2TimeoutsValidation(t *testing.T) {
	fields := ResourceListenerV2().Schema
	for _, test := range []struct {
		field    string
		min, max int
	}{
		{"keep_alive_timeout", 1, 4000},
		{"client_timeout", 1, 300},
		{"member_timeout", 1, 300},
	} {
		t.Run(test.field, func(t *testing.T) {
			field := fields[test.field]
			if field == nil {
				t.Fatal("field is missing")
			}
			for value, valid := range map[int]bool{
				test.min - 1: false, test.min: true, test.max: true, test.max + 1: false,
			} {
				if _, errs := field.ValidateFunc(value, test.field); (len(errs) == 0) != valid {
					t.Errorf("%d: got errors %v, want valid=%t", value, errs, valid)
				}
			}
		})
	}
}
