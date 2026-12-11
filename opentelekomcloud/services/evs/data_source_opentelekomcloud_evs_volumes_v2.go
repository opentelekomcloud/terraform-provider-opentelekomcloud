package evs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v2/cloudvolumes"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/helper/hashcode"
)

func DataSourceEvsVolumesV2() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceEvsVolumesV2Read,

		Schema: map[string]*schema.Schema{
			"volume_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"volume_type_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"availability_zone": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"shareable": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"server_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"enterprise_project_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"metadata": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"volume_ids": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 60,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"dedicated_storage_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dedicated_storage_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"service_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"EVS"}, false),
			},
			"sort_key": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"id", "status", "size", "created_at"}, false),
			},
			"sort_dir": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"asc", "desc"}, false),
			},
			"limit": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(1, 1000),
			},
			"offset": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
			"marker": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"volumes": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"attachments": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"attached_at": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"attached_mode": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"device_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"server_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"volume_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"resource_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"host_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"availability_zone": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"bootable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"volume_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"shareable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"size": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_at": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"update_at": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"wwn": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"enterprise_project_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"serial_number": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"snapshot_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"project_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dedicated_storage_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dedicated_storage_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"metadata": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"volume_image_metadata": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"links": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"href": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"rel": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"iops": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"frozened": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"total_val": {
										Type:     schema.TypeInt,
										Computed: true,
									},
								},
							},
						},
						"throughput": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"frozened": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"total_val": {
										Type:     schema.TypeInt,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func buildQueryOpts(d *schema.ResourceData, cfg *cfg.Config) (cloudvolumes.ListOpts, error) {
	result := cloudvolumes.ListOpts{
		ID:                   d.Get("volume_id").(string),
		Name:                 d.Get("name").(string),
		VolumeTypeID:         d.Get("volume_type_id").(string),
		AvailabilityZone:     d.Get("availability_zone").(string),
		ServerID:             d.Get("server_id").(string),
		Status:               d.Get("status").(string),
		EnterpriseProjectID:  d.Get("enterprise_project_id").(string),
		Metadata:             d.Get("metadata").(string),
		DedicatedStorageID:   d.Get("dedicated_storage_id").(string),
		DedicatedStorageName: d.Get("dedicated_storage_name").(string),
		ServiceType:          d.Get("service_type").(string),
		SortKey:              d.Get("sort_key").(string),
		SortDir:              d.Get("sort_dir").(string),
		Limit:                d.Get("limit").(int),
		Offset:               d.Get("offset").(int),
		Marker:               d.Get("marker").(string),
	}
	if val, ok := d.GetOk("shareable"); ok {
		result.Multiattach = val.(bool)
	}
	if ids := d.Get("volume_ids").([]interface{}); len(ids) != 0 {
		data, err := json.Marshal(ids)
		if err != nil {
			return result, fmt.Errorf("error serializing EVS volume IDs: %w", err)
		}
		result.IDs = string(data)
	}
	return result, nil
}

func sourceEvsAttachment(attachements []cloudvolumes.Attachment, mode string) []map[string]interface{} {
	result := make([]map[string]interface{}, len(attachements))
	for i, attachement := range attachements {
		result[i] = map[string]interface{}{
			"id":            attachement.AttachmentID,
			"attached_at":   attachement.AttachedAt,
			"attached_mode": mode,
			"device_name":   attachement.Device,
			"server_id":     attachement.ServerID,
			"volume_id":     attachement.VolumeID,
			"resource_id":   attachement.ResourceID,
			"host_name":     attachement.HostName,
		}
	}
	return result
}

func sourceEvsVolumes(volumes []cloudvolumes.Volume) ([]map[string]interface{}, []string, error) {
	result := make([]map[string]interface{}, len(volumes))
	ids := make([]string, len(volumes))

	for i, volume := range volumes {
		links := make([]map[string]interface{}, len(volume.Links))
		for j, link := range volume.Links {
			links[j] = map[string]interface{}{"href": link.Href, "rel": link.Rel}
		}
		vMap := map[string]interface{}{
			"id":                     volume.ID,
			"attachments":            sourceEvsAttachment(volume.Attachments, volume.Metadata.AttachedMode),
			"availability_zone":      volume.AvailabilityZone,
			"description":            volume.Description,
			"volume_type":            volume.VolumeType,
			"name":                   volume.Name,
			"service_type":           volume.ServiceType,
			"shareable":              volume.Multiattach,
			"size":                   volume.Size,
			"status":                 volume.Status,
			"create_at":              volume.CreatedAt,
			"update_at":              volume.UpdatedAt,
			"tags":                   volume.Tags,
			"wwn":                    volume.WWN,
			"enterprise_project_id":  volume.EnterpriseProjectID,
			"serial_number":          volume.SerialNumber,
			"snapshot_id":            volume.SnapshotID,
			"project_id":             volume.OsVolTenantAttrTenantID,
			"dedicated_storage_id":   volume.DedicatedStorageID,
			"dedicated_storage_name": volume.DedicatedStorageName,
			"volume_image_metadata":  volume.ImageMetadata,
			"metadata":               sourceEvsVolumeMetadata(volume.Metadata),
			"links":                  links,
			"iops":                   sourceEvsVolumeQoS(volume.IOPS),
			"throughput":             sourceEvsVolumeQoS(volume.Throughput),
		}
		bootable, err := strconv.ParseBool(volume.Bootable)
		if err != nil {
			return nil, nil, fmt.Errorf("the bootable of volume (%s) connot be converted from boolen to string",
				volume.ID)
		}

		vMap["bootable"] = bootable

		result[i] = vMap
		ids[i] = volume.ID
	}
	return result, ids, nil
}

func sourceEvsVolumeQoS(qos *cloudvolumes.QoS) []map[string]interface{} {
	if qos == nil {
		return []map[string]interface{}{}
	}
	return []map[string]interface{}{{
		"id": qos.ID, "frozened": qos.Frozened, "total_val": qos.TotalVal,
	}}
}

func sourceEvsVolumeMetadata(metadata cloudvolumes.VolumeMetadata) map[string]string {
	// Billing/attachment metadata fields are not described in the reviewed OTC documentation.
	return map[string]string{
		"__system__cmkid": metadata.SystemCmkID, "__system__encrypted": metadata.SystemEncrypted,
		"full_clone": metadata.FullClone, "hw:passthrough": metadata.HwPassthrough,
		"orderID": metadata.OrderID, "resourceType": metadata.ResourceType,
		"resourceSpecCode": metadata.ResourceSpecCode, "readonly": metadata.ReadOnly,
		"attached_mode": metadata.AttachedMode,
	}
}

func dataSourceEvsVolumesV2Read(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.BlockStorageV2Client(config.GetRegion(d))
	if err != nil {
		return diag.Errorf("error creating EVS v2 client: %s", err)
	}

	opts, err := buildQueryOpts(d, config)
	if err != nil {
		return diag.FromErr(err)
	}
	volumes, err := cloudvolumes.List(client, opts)
	if err != nil {
		return diag.Errorf("error getting the EVS volume list form server: %s", err)
	}

	filter := d.Get("tags").(map[string]interface{})
	filterVolumes := filterVolumeListByTags(volumes, filter)
	log.Printf("filter %d EVS volumes from %d through options %v", len(filterVolumes), len(volumes), filter)

	vMap, ids, err := sourceEvsVolumes(filterVolumes)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(hashcode.Strings(ids))
	mErr := multierror.Append(nil, d.Set("volumes", vMap))
	if mErr.ErrorOrNil() != nil {
		return diag.Errorf("error saving the detailed information of the EVS disks to state: %s", mErr)
	}
	return nil
}

func filterVolumeListByTags(volumes []cloudvolumes.Volume, filter map[string]interface{}) []cloudvolumes.Volume {
	result := make([]cloudvolumes.Volume, 0, len(volumes))
	for _, volume := range volumes {
		if common.MapContains(volume.Tags, filter) {
			result = append(result, volume)
		}
	}
	return result
}
