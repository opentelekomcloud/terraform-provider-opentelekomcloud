package acceptance

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/acceptance/common"
)

func TestAccEvsRecycleBinVolumesV3_dataSource(t *testing.T) {
	const name = "data.opentelekomcloud_evs_recycle_bin_volumes_v3.test"
	dc := common.InitDataSourceCheck(name)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { common.TestAccPreCheck(t) },
		ProviderFactories: common.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccEvsRecycleBinVolumesV3DataSource,
				Check: resource.ComposeTestCheckFunc(
					dc.CheckResourceExists(),
					resource.TestCheckResourceAttrSet(name, "volume_count"),
					resource.TestCheckResourceAttrSet(name, "volumes.#"),
					resource.TestCheckResourceAttr(name, "limit", "1"),
					resource.TestCheckResourceAttr(name, "service_type", "EVS"),
				),
			},
			{Config: testAccEvsRecycleBinVolumesV3DataSource, PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

const testAccEvsRecycleBinVolumesV3DataSource = `
data "opentelekomcloud_evs_recycle_bin_volumes_v3" "test" {
  service_type = "EVS"
  limit        = 1
}
`
