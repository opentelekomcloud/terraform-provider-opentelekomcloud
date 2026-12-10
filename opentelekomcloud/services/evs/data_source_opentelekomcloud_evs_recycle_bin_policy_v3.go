package evs

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

func DataSourceEvsRecycleBinPolicyV3() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceEvsRecycleBinPolicyV3Read,
		Schema: map[string]*schema.Schema{
			"switch": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"threshold_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"keep_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"region": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func dataSourceEvsRecycleBinPolicyV3Read(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	policy, err := recyclebin.GetPolicy(client)
	if err != nil {
		return diag.Errorf("error reading EVS recycle bin policy: %s", err)
	}
	d.SetId(client.ProjectID)
	return setEvsRecycleBinPolicy(d, policy, config.GetRegion(d))
}
