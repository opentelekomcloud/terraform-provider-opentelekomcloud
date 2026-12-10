package evs

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

func ResourceEvsRecycleBinVolumeRevertV3() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceEvsRecycleBinVolumeRevertV3Create,
		ReadContext:   resourceEvsRecycleBinVolumeActionRead,
		DeleteContext: resourceEvsRecycleBinVolumeActionDelete,
		Schema: map[string]*schema.Schema{
			"volume_id": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.IsUUID,
			},
			"region": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceEvsRecycleBinVolumeRevertV3Create(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	volumeID := d.Get("volume_id").(string)
	if err := recyclebin.Recover(client, volumeID); err != nil {
		return diag.Errorf("error recovering EVS recycle bin volume %s: %s", volumeID, err)
	}
	d.SetId(client.ProjectID + "/" + volumeID)
	return diag.FromErr(d.Set("region", config.GetRegion(d)))
}
