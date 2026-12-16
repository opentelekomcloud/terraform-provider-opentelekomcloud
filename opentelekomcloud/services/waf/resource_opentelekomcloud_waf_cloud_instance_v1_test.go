package waf

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func cloudInstanceTestContext(t *testing.T, handler http.HandlerFunc) context.Context {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := &golangsdk.ServiceClient{
		ProviderClient: &golangsdk.ProviderClient{HTTPClient: *server.Client()},
		Endpoint:       server.URL + "/v1/project/",
	}
	return context.WithValue(context.Background(), keyClientV1, client) //nolint:staticcheck // ClientFromCtx uses this key.
}

func TestCloudInstanceRead(t *testing.T) {
	tests := []struct {
		name        string
		resourceEPS string
		providerEPS string
		status      int
		body        string
		wantID      string
		wantWarning bool
		wantError   bool
	}{
		{"scoped match", "project-a", "", 200, `{"resources":[{"resourceId":"id","resourceType":"hws.resource.type.waf.payperusedomain","resourceSpecCode":"spec","status":1}]}`, "id", false, false},
		{"scoped missing", "project-a", "", 200, `{"resources":[]}`, "id", true, false},
		{"provider scope missing", "", "project-a", 200, `{"resources":[]}`, "id", true, false},
		{"scoped 404", "project-a", "", 404, `{}`, "id", true, false},
		{"unscoped missing", "", "", 200, `{"resources":[]}`, "", false, false},
		{"unscoped 404", "", "", 404, `{}`, "", false, false},
		{"scoped forbidden", "project-a", "", 403, `{}`, "id", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := cloudInstanceTestContext(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v1/project/waf/subscription" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
				}
				w.WriteHeader(tt.status)
				_, _ = fmt.Fprint(w, tt.body)
			})
			d := schema.TestResourceDataRaw(t, ResourceWafCloudInstanceV1().Schema,
				map[string]interface{}{"enterprise_project_id": tt.resourceEPS})
			d.SetId("id")
			if err := d.Set("resource_spec_code", "previous"); err != nil {
				t.Fatal(err)
			}
			diags := resourceCloudInstanceRead(ctx, d, &cfg.Config{EnterpriseProjectID: tt.providerEPS})
			if diags.HasError() != tt.wantError || d.Id() != tt.wantID {
				t.Fatalf("diagnostics=%v ID=%q", diags, d.Id())
			}
			if (len(diags) > 0 && !diags.HasError()) != tt.wantWarning {
				t.Fatalf("warning mismatch: %v", diags)
			}
			if tt.name == "scoped match" && (d.Get("resource_spec_code") != "spec" || d.Get("status") != 1) {
				t.Fatalf("matching response not flattened: %v", d.State())
			}
			if tt.wantWarning && d.Get("resource_spec_code") != "previous" {
				t.Fatalf("unverified read overwrote state: %v", d.State())
			}
		})
	}
}

func TestCloudInstanceCreateAndScopedImport(t *testing.T) {
	ctx := cloudInstanceTestContext(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/project/waf/postpaid":
			if r.URL.Query().Get("enterprise_project_id") != "project-a" {
				t.Errorf("missing project scope: %s", r.URL)
			}
			_, _ = fmt.Fprint(w, `{"resources":[{"resourceId":"id","resourceType":"hws.resource.type.waf.payperusedomain","resourceSpecCode":"spec","status":1}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/project/waf/subscription":
			_, _ = fmt.Fprint(w, `{"resources":[]}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/project/waf/postpaid":
			if r.URL.Query().Get("enterprise_project_id") != "project-a" {
				t.Errorf("delete lost project scope: %s", r.URL)
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	r := ResourceWafCloudInstanceV1()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"website": "dt", "enterprise_project_id": "project-a",
	})
	diags := r.CreateContext(ctx, d, &cfg.Config{})
	if diags.HasError() || len(diags) == 0 || d.Id() != "id" ||
		d.Get("resource_spec_code") != "spec" || d.Get("status") != 1 {
		t.Fatalf("create lost its receipt: ID=%q state=%v diagnostics=%v", d.Id(), d.State(), diags)
	}
	imported := schema.TestResourceDataRaw(t, r.Schema, nil)
	imported.SetId("id/project-a")
	states, err := r.Importer.StateContext(ctx, imported, nil)
	if err != nil || len(states) != 1 || imported.Id() != "id" ||
		imported.Get("enterprise_project_id") != "project-a" || imported.Get("website") != "dt" {
		t.Fatalf("scoped import: state=%v error=%v", imported.State(), err)
	}
	diags = r.ReadContext(ctx, imported, &cfg.Config{})
	if diags.HasError() || len(diags) == 0 || imported.Id() != "id" {
		t.Fatalf("scoped import read: ID=%q diagnostics=%v", imported.Id(), diags)
	}
	if diags = r.DeleteContext(ctx, imported, &cfg.Config{}); diags.HasError() {
		t.Fatalf("scoped delete: %v", diags)
	}
}

func TestCloudInstanceImportFormat(t *testing.T) {
	for _, input := range []string{"", "/project", "id/", "id/project/extra", "id/ project"} {
		t.Run(fmt.Sprintf("%q", input), func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceWafCloudInstanceV1().Schema, nil)
			d.SetId(input)
			if _, err := importCloudInstance(context.Background(), d, nil); err == nil ||
				!strings.Contains(err.Error(), "import ID must be") {
				t.Fatalf("invalid input %q: %v", input, err)
			}
		})
	}
	d := schema.TestResourceDataRaw(t, ResourceWafCloudInstanceV1().Schema, nil)
	d.SetId("legacy-id")
	_, err := importCloudInstance(context.Background(), d, nil)
	if err != nil || d.Id() != "legacy-id" {
		t.Fatalf("legacy import: %q, %v", d.Id(), err)
	}
}
