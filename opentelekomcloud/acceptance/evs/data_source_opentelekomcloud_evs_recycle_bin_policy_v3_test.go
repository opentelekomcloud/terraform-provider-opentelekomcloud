package acceptance

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
)

func TestAccEvsRecycleBinPolicyV3_dataSource(t *testing.T) {
	const name = "data.opentelekomcloud_evs_recycle_bin_policy_v3.test"
	dc := common.InitDataSourceCheck(name)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccEvsRecycleBinPolicyV3DataSource,
				Check: resource.ComposeTestCheckFunc(
					dc.CheckResourceExists(),
					resource.TestCheckResourceAttrSet(name, "switch"),
					resource.TestCheckResourceAttrSet(name, "threshold_time"),
					resource.TestCheckResourceAttrSet(name, "keep_time"),
				),
			},
			{Config: testAccEvsRecycleBinPolicyV3DataSource, PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

const testAccEvsRecycleBinPolicyV3DataSource = `
data "opentelekomcloud_evs_recycle_bin_policy_v3" "test" {}
`
