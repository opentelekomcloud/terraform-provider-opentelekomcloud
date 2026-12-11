package evs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func evsTestConfig(t *testing.T, version string, handler http.HandlerFunc) *cfg.Config {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &cfg.Config{
		Region: "eu-de",
		HwClient: &golangsdk.ProviderClient{
			ProjectID: "project",
			EndpointLocator: func(_ golangsdk.EndpointOpts) (string, error) {
				return server.URL + "/" + version + "/project/", nil
			},
		},
	}
}

func evsTestResponse(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if _, err := fmt.Fprint(w, body); err != nil {
		t.Error(err)
	}
}

const evsVolumeExtendedJSON = `{"volume":{
	"id":"disk","name":"disk","description":"description","size":12,"volume_type":"GPSSD2",
	"availability_zone":"az","status":"available","snapshot_id":"snapshot","multiattach":true,
	"created_at":"2020-03-27T15:35:03.000000","updated_at":"2020-03-27T15:55:03.000000",
	"bootable":"false","service_type":"EVS","os-vol-tenant-attr:tenant_id":"project",
	"metadata":{"hw:passthrough":"true","__system__cmkid":"key","__system__encrypted":"1"},
	"volume_image_metadata":{"image_id":"image","min_disk":12,"nested":{"enabled":false}},
	"links":[{"href":"https://example.com/disk","rel":"self"}],
	"iops":{"id":"iops-id","frozened":false,"total_val":3000},
	"throughput":{"id":"throughput-id","frozened":true,"total_val":125},
	"attachments":[{"id":"disk","attachment_id":"attachment","server_id":"server",
	"device":"/dev/vdb","volume_id":"disk","host_name":"host","attached_at":"2020-03-27T15:35:03.000000"}]
}}`

func TestEvsVolumeV3PerformanceCreateAndRead(t *testing.T) {
	config := evsTestConfig(t, "v3", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3/project/cloudvolumes":
			if r.Method != http.MethodPost {
				t.Errorf("unexpected create method: %s", r.Method)
			}
			var body struct {
				Volume map[string]interface{} `json:"volume"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			want := map[string]interface{}{
				"availability_zone": "az", "volume_type": "GPSSD2", "name": "disk",
				"description": "description", "size": float64(12), "snapshot_id": "snapshot",
				"multiattach": true, "iops": float64(3000), "throughput": float64(125),
				"metadata": map[string]interface{}{"hw:passthrough": "true", "__system__cmkid": "key", "__system__encrypted": "1"},
			}
			if !reflect.DeepEqual(body.Volume, want) {
				t.Errorf("request mappings changed: %#v", body.Volume)
			}
			evsTestResponse(t, w, `{"job_id":"job"}`)
		case "/v1/project/jobs/job":
			evsTestResponse(t, w, `{"status":"SUCCESS","entities":{"volume_id":"disk"}}`)
		case "/v3/project/os-vendor-volumes/disk":
			evsTestResponse(t, w, evsVolumeExtendedJSON)
		case "/v3/project/os-vendor-volumes/disk/tags":
			evsTestResponse(t, w, `{"tags":[]}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	res := ResourceEvsStorageVolumeV3()
	values := map[string]interface{}{
		"availability_zone": "az", "volume_type": "GPSSD2", "size": 12, "name": "disk",
		"description": "description", "snapshot_id": "snapshot", "multiattach": true,
		"kms_id": "key", "device_type": "SCSI", "iops": 3000, "throughput": 125,
	}
	d := schema.TestResourceDataRaw(t, res.Schema, values)
	if diags := res.CreateContext(context.Background(), d, config); diags.HasError() {
		t.Fatal(diags)
	}
	for key, want := range map[string]interface{}{
		"iops": 3000, "throughput": 125, "iops_info.0.frozened": false,
		"throughput_info.0.frozened": true, "service_type": "EVS", "project_id": "project",
		"status": "available", "bootable": "false", "created_at": "2020-03-27T15:35:03Z",
		"volume_image_metadata.min_disk": "12", "volume_image_metadata.nested": `{"enabled":false}`,
		"links.0.rel": "self",
	} {
		if got := d.Get(key); got != want {
			t.Errorf("%s: got %#v, want %#v", key, got, want)
		}
	}
	attachment := d.Get("attachment").(*schema.Set).List()[0].(map[string]interface{})
	if attachment["id"] != "disk" || attachment["instance_id"] != "server" || attachment["attachment_id"] != "attachment" {
		t.Fatalf("attachment mappings changed: %#v", attachment)
	}
	res.CustomizeDiff = nil
	diff, err := res.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(values), config)
	if err != nil || (diff != nil && !diff.Empty()) {
		t.Fatalf("unchanged GPSSD2 configuration must have no diff: %#v %v", diff, err)
	}
	values["iops"] = 3500
	diff, err = res.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(values), config)
	if err != nil || diff == nil || !diff.RequiresNew() {
		t.Fatalf("IOPS changes must require replacement: %#v %v", diff, err)
	}
}

func TestEvsVolumeV3OptionalQoS(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		iops, info int
	}{
		{"absent GPSSD2 preserves known settings", `{"volume":{"id":"disk","volume_type":"GPSSD2"}}`, 3000, 0},
		{"null SSD clears settings", `{"volume":{"id":"disk","volume_type":"SSD","iops":null,"throughput":null}}`, 0, 0},
		{"zero QoS remains present", `{"volume":{"id":"disk","volume_type":"GPSSD2","iops":{"total_val":0,"frozened":false},"throughput":{"total_val":0}}}`, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := evsTestConfig(t, "v3", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v3/project/os-vendor-volumes/disk/tags" {
					evsTestResponse(t, w, `{"tags":[]}`)
				} else {
					evsTestResponse(t, w, tc.body)
				}
			})
			res := ResourceEvsStorageVolumeV3()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"iops": 3000, "throughput": 125})
			d.SetId("disk")
			for key, value := range map[string]interface{}{
				"iops_info":             []map[string]interface{}{{"id": "stale", "total_val": 3000}},
				"links":                 []map[string]interface{}{{"href": "stale", "rel": "self"}},
				"volume_image_metadata": map[string]string{"stale": "value"},
			} {
				if err := d.Set(key, value); err != nil {
					t.Fatal(err)
				}
			}
			if diags := res.ReadContext(context.Background(), d, config); diags.HasError() {
				t.Fatal(diags)
			}
			if d.Get("iops") != tc.iops || len(d.Get("iops_info").([]interface{})) != tc.info ||
				len(d.Get("links").([]interface{})) != 0 || len(d.Get("volume_image_metadata").(map[string]interface{})) != 0 {
				t.Fatalf("unexpected optional state: %#v", d.State())
			}
		})
	}
}

func TestEvsVolumeV3PerformanceErrors(t *testing.T) {
	for _, status := range []int{400, 403, 404, 200} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			config := evsTestConfig(t, "v3", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				evsTestResponse(t, w, `{"volume":{"iops":{"total_val":"invalid"}}}`)
			})
			res := ResourceEvsStorageVolumeV3()
			d := schema.TestResourceDataRaw(t, res.Schema, nil)
			d.SetId("disk")
			diags := res.ReadContext(context.Background(), d, config)
			if diags.HasError() != (status != 404) || (d.Id() == "") != (status == 404) {
				t.Fatalf("unexpected error/not-found handling: %s %v", d.Id(), diags)
			}
		})
	}
	config := evsTestConfig(t, "v3", func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("missing GPSSD2 performance must not reach the API")
	})
	d := schema.TestResourceDataRaw(t, ResourceEvsStorageVolumeV3().Schema, map[string]interface{}{
		"availability_zone": "az", "volume_type": "GPSSD2", "size": 12,
	})
	if diags := resourceEvsVolumeV3Create(context.Background(), d, config); !diags.HasError() || d.Id() != "" {
		t.Fatalf("missing settings must not produce a volume: %v", diags)
	}
}
