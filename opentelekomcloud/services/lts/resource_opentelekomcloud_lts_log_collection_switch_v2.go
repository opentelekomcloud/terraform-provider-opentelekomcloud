package lts

import (
	"context"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	lc "github.com/opentelekomcloud/gophertelekomcloud/openstack/lts/v2/log-collection"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

var logCollectionSwitchNonUpdatableParams = []string{"action"}

func ResourceLogCollectionSwitchV2() *schema.Resource {
	return &schema.Resource{
		CreateContext: ResourceLogCollectionSwitchCreate,
		ReadContext:   ResourceLogCollectionSwitchRead,
		UpdateContext: ResourceLogCollectionSwitchUpdate,
		DeleteContext: ResourceLogCollectionSwitchDelete,

		CustomizeDiff: common.FlexibleForceNew(logCollectionSwitchNonUpdatableParams),

		Schema: map[string]*schema.Schema{
			"region": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"action": {
				Type:     schema.TypeString,
				Required: true,
				ValidateFunc: validation.StringInSlice([]string{
					"enable", "disable",
				}, false),
			},
			"enable_force_new": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"true", "false"}, false),
			},
		},
	}
}

func ResourceLogCollectionSwitchCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := common.ClientFromCtx(ctx, keyClientV2, func() (*golangsdk.ServiceClient, error) {
		return config.LtsV2Client(config.GetRegion(d))
	})
	if err != nil {
		return fmterr.Errorf(errCreationV2Client, err)
	}

	action := d.Get("action").(string)

	if action == "enable" {
		err := lc.Enable(client)
		if err != nil {
			return diag.Errorf("unable to %s the log collection switch: %s", action, err)
		}
	} else {
		err := lc.Disable(client)
		if err != nil {
			return diag.Errorf("unable to %s the log collection switch: %s", action, err)
		}
	}

	generateUUID, err := uuid.GenerateUUID()
	if err != nil {
		return diag.Errorf("unable to generate ID: %s", err)
	}
	d.SetId(generateUUID)

	return nil
}

func ResourceLogCollectionSwitchRead(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	return nil
}

func ResourceLogCollectionSwitchUpdate(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	return nil
}

func ResourceLogCollectionSwitchDelete(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	errorMsg := `This resource is only a one-time action resource for enabling or disabling log collection switch. Deleting
this resource will not clear the corresponding request record, but will only remove the resource information from the tfstate file.`
	return diag.Diagnostics{
		diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  errorMsg,
		},
	}
}
