package evs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

func DataSourceEvsRecycleBinVolumeV3() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceEvsRecycleBinVolumeV3Read,
		Schema: map[string]*schema.Schema{
			"volume_id": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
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
			"region": {Type: schema.TypeString, Computed: true},
		},
	}
}

func dataSourceEvsRecycleBinVolumeV3Read(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV3Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(errCreationClient, err)
	}
	id := d.Get("volume_id").(string)
	volume, err := recyclebin.Get(client, id)
	if err != nil {
		return diag.Errorf("error reading recycled EVS volume %s: %s", id, err)
	}
	if volume.ID != id {
		return diag.Errorf("recycled EVS volume response ID %q does not match requested ID %q", volume.ID, id)
	}
	values, err := flattenEvsRecycleBinVolume(*volume)
	if err != nil {
		return diag.FromErr(err)
	}
	mErr := multierror.Append(nil, d.Set("region", config.GetRegion(d)))
	for key, value := range values {
		if key != "id" {
			mErr = multierror.Append(mErr, d.Set(key, value))
		}
	}
	if err := mErr.ErrorOrNil(); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(volume.ID)
	return nil
}

func flattenEvsRecycleBinVolume(volume recyclebin.Volume) (map[string]interface{}, error) {
	multiattach, err := evsRecycleBinJSONText(volume.Multiattach)
	if err != nil {
		return nil, fmt.Errorf("error flattening multiattach for recycled volume %s: %w", volume.ID, err)
	}
	imageMetadata, err := evsRecycleBinJSONText(volume.VolumeImageMetadata)
	if err != nil {
		return nil, fmt.Errorf("error flattening image metadata for recycled volume %s: %w", volume.ID, err)
	}
	metadata := make(map[string]string, len(volume.Metadata))
	for key, raw := range volume.Metadata {
		value, err := evsRecycleBinJSONText(raw)
		if err != nil {
			return nil, fmt.Errorf("error flattening metadata %s for recycled volume %s: %w", key, volume.ID, err)
		}
		metadata[key] = value
	}
	attachments := make([]map[string]interface{}, len(volume.Attachments))
	for i, attachment := range volume.Attachments {
		attachments[i] = map[string]interface{}{
			"attached_at": attachment.AttachedAt, "attachment_id": attachment.AttachmentID,
			"device": attachment.Device, "host_name": attachment.HostName, "id": attachment.ID,
			"server_id": attachment.ServerID, "volume_id": attachment.VolumeID,
		}
	}
	return map[string]interface{}{
		"id": volume.ID, "name": volume.Name, "description": volume.Description,
		"status": volume.Status, "attachments": attachments, "multiattach": multiattach,
		"size": volume.Size, "metadata": metadata, "bootable": volume.Bootable, "tags": volume.Tags,
		"availability_zone": volume.AvailabilityZone, "created_at": volume.CreatedAt,
		"service_type": volume.ServiceType, "updated_at": volume.UpdatedAt,
		"volume_type": volume.VolumeType, "enterprise_project_id": volume.EnterpriseProjectID,
		"plan_delete_at": volume.PlanDeleteAt, "pre_deleted_at": volume.PreDeletedAt,
		"volume_image_metadata": imageMetadata, "wwn": volume.WWN,
	}, nil
}

func evsRecycleBinJSONText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return "", err
	}
	// OTC documents strings but also returns booleans and objects in its examples.
	if compact.Bytes()[0] == '"' {
		var value string
		if err := json.Unmarshal(compact.Bytes(), &value); err != nil {
			return "", err
		}
		return value, nil
	}
	return compact.String(), nil
}
