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

func ResourceEvsRecycleBinVolumeDeleteV3() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceEvsRecycleBinVolumeDeleteV3Create,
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

func resourceEvsRecycleBinVolumeDeleteV3Create(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	volumeID := d.Get("volume_id").(string)
	if err := recyclebin.Delete(client, volumeID); err != nil {
		return diag.Errorf("error permanently deleting EVS recycle bin volume %s: %s", volumeID, err)
	}
	d.SetId(client.ProjectID + "/" + volumeID)
	return diag.FromErr(d.Set("region", config.GetRegion(d)))
}

func resourceEvsRecycleBinVolumeActionRead(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	// A successful action has no queryable API object; refresh must not replay it.
	return nil
}

func resourceEvsRecycleBinVolumeActionDelete(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
	d.SetId("")
	return diag.Diagnostics{{
		Severity: diag.Warning,
		Summary:  "Only the one-time action receipt was removed from Terraform state; the disk action is not reversed.",
	}}
}
