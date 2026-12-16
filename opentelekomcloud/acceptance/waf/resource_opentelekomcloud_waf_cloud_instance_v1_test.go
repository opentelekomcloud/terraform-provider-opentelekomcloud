package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/cloud"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/env"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

const wafCloudInstanceResourceName = "opentelekomcloud_waf_cloud_instance_v1.cloud_1"
const wafCloudPostPaidDomainResourceType = "hws.resource.type.waf.payperusedomain"

func getWafCloudInstanceResourceFunc(config *cfg.Config, state *terraform.ResourceState) (interface{}, error) {
	client, err := config.WafDedicatedV1Client(env.OS_REGION_NAME)
	if err != nil {
		return nil, fmt.Errorf("error creating OpenTelekomCloud WAF dedicated client: %w", err)
	}

	projectID := state.Primary.Attributes["enterprise_project_id"]
	if projectID == "" {
		projectID = config.EnterpriseProjectID
	}

	return getWafCloudInstanceResource(client, state.Primary.ID, projectID)
}

func TestAccWafCloudInstanceV1_basic(t *testing.T) {
	testAccWafCloudInstanceV1(t, "", resource.TestStep{
		ResourceName:            wafCloudInstanceResourceName,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"website", "charging_mode"},
	})
}

func TestAccWafCloudInstanceV1_enterpriseProject(t *testing.T) {
	projectID := env.OS_ENTERPRISE_PROJECT_ID
	if projectID == "" || projectID == "0" {
		t.Skip("OS_ENTERPRISE_PROJECT_ID must specify a non-default enterprise project")
	}

	testAccWafCloudInstanceV1(t, projectID, resource.TestStep{
		ResourceName:            wafCloudInstanceResourceName,
		ImportState:             true,
		ImportStateIdFunc:       testAccWafCloudInstanceScopedImportID,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"charging_mode"},
	})
}

func testAccWafCloudInstanceV1(t *testing.T, projectID string, importStep resource.TestStep) {
	t.Helper()

	var cloudResource cloud.ResourceResponse
	rc := common.InitResourceCheck(wafCloudInstanceResourceName, &cloudResource, getWafCloudInstanceResourceFunc)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccWafCloudInstanceV1Config(projectID),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(wafCloudInstanceResourceName, "charging_mode", "postPaid"),
					resource.TestCheckResourceAttr(wafCloudInstanceResourceName, "website", "dt"),
					resource.TestCheckResourceAttrSet(wafCloudInstanceResourceName, "resource_spec_code"),
					resource.TestCheckResourceAttrSet(wafCloudInstanceResourceName, "status"),
				),
			},
			importStep,
		},
	})
}

func testAccWafCloudInstanceScopedImportID(state *terraform.State) (string, error) {
	resourceState, ok := state.RootModule().Resources[wafCloudInstanceResourceName]
	if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
		return "", fmt.Errorf("cloud WAF resource not found in state")
	}
	projectID := resourceState.Primary.Attributes["enterprise_project_id"]
	if projectID != env.OS_ENTERPRISE_PROJECT_ID {
		return "", fmt.Errorf("expected enterprise project %q in state, got %q", env.OS_ENTERPRISE_PROJECT_ID, projectID)
	}
	return resourceState.Primary.ID + "/" + projectID, nil
}

func getWafCloudInstanceResource(client *golangsdk.ServiceClient, id, projectID string) (*cloud.ResourceResponse, error) {
	subscription, err := cloud.GetWithEpsID(client, projectID)
	if err != nil {
		return nil, err
	}

	for i := range subscription.Resources {
		r := &subscription.Resources[i]
		if r.ResourceType == wafCloudPostPaidDomainResourceType && r.ID == id {
			return r, nil
		}
	}

	return nil, golangsdk.ErrDefault404{
		ErrUnexpectedResponseCode: golangsdk.ErrUnexpectedResponseCode{
			Body: []byte(fmt.Sprintf("the cloud WAF (%s) does not exist", id)),
		},
	}
}

func testAccWafCloudInstanceV1Config(projectID string) string {
	var enterpriseProjectArg string
	if projectID != "" {
		enterpriseProjectArg = fmt.Sprintf("  enterprise_project_id = %q\n", projectID)
	}

	return fmt.Sprintf(`
resource "opentelekomcloud_waf_cloud_instance_v1" "cloud_1" {
  charging_mode         = "postPaid"
  website               = "dt"
%s}
`, enterpriseProjectArg)
}
