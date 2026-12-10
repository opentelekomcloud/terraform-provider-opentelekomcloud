package evs

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/helper/hashcode"
)

func DataSourceEvsRecycleBinVolumesV3() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceEvsRecycleBinVolumesV3Read,
		Schema: map[string]*schema.Schema{
			"name":              {Type: schema.TypeString, Optional: true, ValidateFunc: validation.StringLenBetween(0, 64)},
			"status":            {Type: schema.TypeString, Optional: true},
			"limit":             {Type: schema.TypeInt, Optional: true, Default: 1000, ValidateFunc: validation.IntBetween(1, 1000)},
			"availability_zone": {Type: schema.TypeString, Optional: true},
			"service_type":      {Type: schema.TypeString, Optional: true, ValidateFunc: validation.StringInSlice([]string{"EVS"}, false)},
			"offset":            {Type: schema.TypeInt, Optional: true, Default: 0, ValidateFunc: validation.IntAtLeast(0)},
			"volume_count":      {Type: schema.TypeInt, Computed: true},
			"region":            {Type: schema.TypeString, Computed: true},
			"volumes": {
				Type: schema.TypeList, Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id":          {Type: schema.TypeString, Computed: true},
						"name":        {Type: schema.TypeString, Computed: true},
						"description": {Type: schema.TypeString, Computed: true},
						"status":      {Type: schema.TypeString, Computed: true},
						"multiattach": {Type: schema.TypeString, Computed: true},
						"size":        {Type: schema.TypeInt, Computed: true},
						"metadata": {
							Type: schema.TypeMap, Computed: true,
							Elem: &schema.Schema{Type: schema.TypeString},
						},
						"bootable": {Type: schema.TypeString, Computed: true},
						"tags": {
							Type: schema.TypeMap, Computed: true,
							Elem: &schema.Schema{Type: schema.TypeString},
						},
						"availability_zone":     {Type: schema.TypeString, Computed: true},
						"created_at":            {Type: schema.TypeString, Computed: true},
						"service_type":          {Type: schema.TypeString, Computed: true},
						"updated_at":            {Type: schema.TypeString, Computed: true},
						"volume_type":           {Type: schema.TypeString, Computed: true},
						"enterprise_project_id": {Type: schema.TypeString, Computed: true},
						"plan_delete_at":        {Type: schema.TypeString, Computed: true},
						"pre_deleted_at":        {Type: schema.TypeString, Computed: true},
						"volume_image_metadata": {Type: schema.TypeString, Computed: true},
						"wwn":                   {Type: schema.TypeString, Computed: true},
						"attachments": {
							Type: schema.TypeList, Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"attached_at":   {Type: schema.TypeString, Computed: true},
									"attachment_id": {Type: schema.TypeString, Computed: true},
									"device":        {Type: schema.TypeString, Computed: true},
									"host_name":     {Type: schema.TypeString, Computed: true},
									"id":            {Type: schema.TypeString, Computed: true},
									"server_id":     {Type: schema.TypeString, Computed: true},
									"volume_id":     {Type: schema.TypeString, Computed: true},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceEvsRecycleBinVolumesV3Read(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	opts := recyclebin.ListOpts{
		Name:             d.Get("name").(string),
		Status:           d.Get("status").(string),
		Limit:            d.Get("limit").(int),
		AvailabilityZone: d.Get("availability_zone").(string),
		ServiceType:      d.Get("service_type").(string),
		Offset:           d.Get("offset").(int),
	}
	volumes, err := recyclebin.List(client, opts)
	if err != nil {
		return diag.Errorf("error listing recycled EVS volumes: %s", err)
	}
	sort.Slice(volumes, func(i, j int) bool { return volumes[i].ID < volumes[j].ID })
	values := make([]map[string]interface{}, len(volumes))
	for i, volume := range volumes {
		if volume.ID == "" {
			return diag.Errorf("recycled EVS volume list contains a volume without an ID")
		}
		values[i], err = flattenEvsRecycleBinVolume(volume)
		if err != nil {
			return diag.FromErr(err)
		}
	}
	mErr := multierror.Append(nil,
		d.Set("volumes", values), d.Set("volume_count", len(values)), d.Set("region", config.GetRegion(d)),
	)
	if err := mErr.ErrorOrNil(); err != nil {
		return diag.FromErr(err)
	}
	query, err := json.Marshal(opts)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(fmt.Sprintf("%s/%s/%d", client.ProjectID, config.GetRegion(d), hashcode.String(string(query))))
	return nil
}
