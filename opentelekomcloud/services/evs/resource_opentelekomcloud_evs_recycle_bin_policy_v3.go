package evs

import (
	"context"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

func ResourceEvsRecycleBinPolicyV3() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceEvsRecycleBinPolicyV3Write,
		ReadContext:   resourceEvsRecycleBinPolicyV3Read,
		UpdateContext: resourceEvsRecycleBinPolicyV3Write,
		DeleteContext: resourceEvsRecycleBinPolicyV3Delete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"switch": {
				Type:     schema.TypeBool,
				Required: true,
			},
			"threshold_time": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(1, 1000),
			},
			"keep_time": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(1, 365),
			},
			"region": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceEvsRecycleBinPolicyV3Write(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	if d.Id() != "" && d.Id() != client.ProjectID {
		return diag.Errorf("recycle bin policy ID must match the authenticated project ID %s", client.ProjectID)
	}
	opts := recyclebin.UpdatePolicyOpts{Switch: pointerto.Bool(d.Get("switch").(bool))}
	if value, ok := d.GetOk("threshold_time"); ok {
		opts.ThresholdTime = pointerto.Int(value.(int))
	}
	if value, ok := d.GetOk("keep_time"); ok {
		opts.KeepTime = pointerto.Int(value.(int))
	}
	policy, err := recyclebin.UpdatePolicy(client, opts)
	if err != nil {
		return diag.Errorf("error updating EVS recycle bin policy: %s", err)
	}
	d.SetId(client.ProjectID)
	return setEvsRecycleBinPolicy(d, policy, config.GetRegion(d))
}

func resourceEvsRecycleBinPolicyV3Read(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	if d.Id() != client.ProjectID {
		return diag.Errorf("recycle bin policy ID must match the authenticated project ID %s", client.ProjectID)
	}
	policy, err := recyclebin.GetPolicy(client)
	if err != nil {
		return common.CheckDeletedDiag(d, err, "EVS recycle bin policy")
	}
	return setEvsRecycleBinPolicy(d, policy, config.GetRegion(d))
}

func resourceEvsRecycleBinPolicyV3Delete(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	if d.Id() != client.ProjectID {
		return diag.Errorf("recycle bin policy ID must match the authenticated project ID %s", client.ProjectID)
	}
	// The policy has no DELETE API; destruction disables recycling without deleting disks.
	_, err = recyclebin.UpdatePolicy(client, recyclebin.UpdatePolicyOpts{Switch: pointerto.Bool(false)})
	if err != nil {
		return diag.Errorf("error disabling EVS recycle bin; empty the recycle bin before destruction: %s", err)
	}
	d.SetId("")
	return nil
}

func setEvsRecycleBinPolicy(d *schema.ResourceData, policy *recyclebin.Policy, region string) diag.Diagnostics {
	err := multierror.Append(nil,
		d.Set("switch", policy.Switch),
		d.Set("threshold_time", policy.ThresholdTime),
		d.Set("keep_time", policy.KeepTime),
		d.Set("region", region),
	)
	return diag.FromErr(err.ErrorOrNil())
}
