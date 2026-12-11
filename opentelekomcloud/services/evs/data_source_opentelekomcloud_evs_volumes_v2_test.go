package evs

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const evsVolumesExtendedJSON = `{"volumes":[{
	"id":"disk","name":"disk & one","bootable":"false","status":"available","size":12,"volume_type":"GPSSD2",
	"enterprise_project_id":"enterprise","serial_number":"serial","snapshot_id":"snapshot",
	"os-vol-tenant-attr:tenant_id":"project","dedicated_storage_id":"storage","dedicated_storage_name":"pool",
	"metadata":{"__system__cmkid":"key","attached_mode":"rw"},"tags":{"muh":"value"},
	"volume_image_metadata":{"image_id":"image"},"links":[{"href":"https://example.com/disk","rel":"self"}],
	"iops":{"id":"iops","frozened":false,"total_val":3000},"throughput":{"id":"throughput","frozened":true,"total_val":125},
	"attachments":[{"id":"disk","attachment_id":"attachment","volume_id":"disk","server_id":"server",
	"host_name":"host","device":"/dev/vdb","attached_at":"2020-03-27T15:35:03.000000"}]
}]}`

func TestEvsVolumesV2QueryAndExtendedFields(t *testing.T) {
	config := evsTestConfig(t, "v2", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/project/cloudvolumes/detail" {
			t.Errorf("unexpected query: %s %s", r.Method, r.URL)
		}
		want := url.Values{
			"id": {"disk"}, "ids": {`["disk","second"]`}, "name": {"disk & one"},
			"volume_type_id": {"type"}, "availability_zone": {"az"}, "server_id": {"server"},
			"multiattach": {"true"}, "status": {"available"}, "metadata": {`{"key":"value"}`},
			"enterprise_project_id": {"all_granted_eps"}, "dedicated_storage_id": {"storage"},
			"dedicated_storage_name": {"pool"}, "service_type": {"EVS"}, "sort_key": {"created_at"},
			"sort_dir": {"asc"}, "limit": {"1"}, "offset": {"2"}, "marker": {"previous"},
		}
		if !reflect.DeepEqual(r.URL.Query(), want) {
			t.Errorf("query mappings changed: %#v", r.URL.Query())
		}
		evsTestResponse(t, w, evsVolumesExtendedJSON)
	})
	res := DataSourceEvsVolumesV2()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"volume_id": "disk", "volume_ids": []interface{}{"disk", "second"}, "name": "disk & one",
		"volume_type_id": "type", "availability_zone": "az", "server_id": "server", "shareable": true,
		"status": "available", "metadata": `{"key":"value"}`, "enterprise_project_id": "all_granted_eps",
		"dedicated_storage_id": "storage", "dedicated_storage_name": "pool", "service_type": "EVS",
		"sort_key": "created_at", "sort_dir": "asc", "limit": 1, "offset": 2, "marker": "previous",
		"tags": map[string]interface{}{"muh": "value"},
	})
	if diags := res.ReadContext(context.Background(), d, config); diags.HasError() {
		t.Fatal(diags)
	}
	for key, want := range map[string]interface{}{
		"volumes.0.id": "disk", "volumes.0.enterprise_project_id": "enterprise",
		"volumes.0.serial_number": "serial", "volumes.0.project_id": "project",
		"volumes.0.iops.0.frozened": false, "volumes.0.throughput.0.frozened": true,
		"volumes.0.iops.0.total_val": 3000, "volumes.0.volume_image_metadata.image_id": "image",
		"volumes.0.attachments.0.id": "attachment", "volumes.0.attachments.0.resource_id": "disk",
		"volumes.0.attachments.0.attached_mode": "rw", "volumes.0.metadata.__system__cmkid": "key",
	} {
		if d.Get(key) != want {
			t.Errorf("%s: got %#v, want %#v", key, d.Get(key), want)
		}
	}
	if d.Id() == "" {
		t.Fatal("missing existing hash-based data-source ID")
	}
}

func TestEvsVolumesV2OptionalQoSAndEmptyResults(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		count, qos int
	}{
		{"absent", `{"volumes":[{"id":"disk","bootable":"false"}]}`, 1, 0},
		{"null", `{"volumes":[{"id":"disk","bootable":"false","iops":null,"throughput":null}]}`, 1, 0},
		{"zero", `{"volumes":[{"id":"disk","bootable":"false","iops":{"total_val":0,"frozened":false},"throughput":{"total_val":0,"frozened":false}}]}`, 1, 1},
		{"empty", `{"volumes":[]}`, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := evsTestConfig(t, "v2", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RawQuery != "" {
					t.Errorf("omitted filters became query parameters: %s", r.URL.RawQuery)
				}
				evsTestResponse(t, w, tc.body)
			})
			res := DataSourceEvsVolumesV2()
			d := schema.TestResourceDataRaw(t, res.Schema, nil)
			if err := d.Set("volumes", []map[string]interface{}{{"id": "stale", "iops": []map[string]interface{}{{"id": "stale", "total_val": 100}}}}); err != nil {
				t.Fatal(err)
			}
			if diags := res.ReadContext(context.Background(), d, config); diags.HasError() {
				t.Fatal(diags)
			}
			result := d.Get("volumes").([]interface{})
			if len(result) != tc.count {
				t.Fatalf("stale volumes not cleared: %#v", result)
			}
			if tc.count != 0 {
				qos := result[0].(map[string]interface{})["iops"].([]interface{})
				if len(qos) != tc.qos {
					t.Fatalf("unexpected optional QoS: %#v", qos)
				}
				if len(qos) != 0 && qos[0].(map[string]interface{})["frozened"] != false {
					t.Fatal("false frozened value was lost")
				}
			}
		})
	}
}

func TestEvsVolumesV2ReadErrors(t *testing.T) {
	for _, body := range []string{
		`{"volumes":[{"bootable":"false","iops":{"total_val":"invalid"}}]}`,
		`{"volumes":[{"id":"disk","bootable":"invalid"}]}`,
	} {
		config := evsTestConfig(t, "v2", func(w http.ResponseWriter, _ *http.Request) {
			evsTestResponse(t, w, body)
		})
		res := DataSourceEvsVolumesV2()
		d := schema.TestResourceDataRaw(t, res.Schema, nil)
		if diags := res.ReadContext(context.Background(), d, config); !diags.HasError() {
			t.Fatalf("invalid response was accepted: %v", diags)
		}
	}
	config := evsTestConfig(t, "v2", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})
	res := DataSourceEvsVolumesV2()
	d := schema.TestResourceDataRaw(t, res.Schema, nil)
	if diags := res.ReadContext(context.Background(), d, config); !diags.HasError() {
		t.Fatal("API errors must propagate")
	}
}
