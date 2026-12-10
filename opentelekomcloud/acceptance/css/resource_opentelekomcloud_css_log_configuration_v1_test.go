package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common/quotas"
)

func TestAccCssLogConfigurationV1_basic(t *testing.T) {
	name := fmt.Sprintf("css-%s", acctest.RandString(10))
	resourceName := "opentelekomcloud_css_log_configuration_v1.config"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			common.TestAccPreCheck(t)
			quotas.BookMany(t, sharedFlavorQuotas(t, 1, 100))
		},
		ProviderFactories: common.TestAccProviderFactories,
		CheckDestroy:      testAccCheckCssClusterV1Destroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCssLogConfigurationV1Basic(name, "css/log", "16:00 GMT+01:00"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "cluster_id",
						"opentelekomcloud_css_cluster_v1.cluster", "id"),
					resource.TestCheckResourceAttr(resourceName, "bucket", "tf-log-testing"),
					resource.TestCheckResourceAttr(resourceName, "base_path", "css/log"),
					resource.TestCheckResourceAttr(resourceName, "period", "16:00 GMT+01:00"),
				),
			},
			{
				Config: testAccCssLogConfigurationV1Basic(name, "css/log-updated", "17:00 GMT+01:00"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "base_path", "css/log-updated"),
					resource.TestCheckResourceAttr(resourceName, "period", "17:00 GMT+01:00"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCssLogConfigurationV1Basic(name, basePath, period string) string {
	return fmt.Sprintf(`
%s

resource "opentelekomcloud_obs_bucket" "bucket" {
  bucket        = "tf-log-testing"
  force_destroy = true
}

resource "opentelekomcloud_css_log_configuration_v1" "config" {
  cluster_id = opentelekomcloud_css_cluster_v1.cluster.id
  bucket     = opentelekomcloud_obs_bucket.bucket.bucket
  agency     = "%s"
  base_path  = "%s"
  period     = "%s"
}
`, testAccCssClusterV1Basic(name), osAgency, basePath, period)
}
