---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_recycle_bin_volume_v3"
sidebar_current: "docs-opentelekomcloud-datasource-evs-recycle-bin-volume-v3"
description: |-
  Reads an EVS disk in the recycle bin within OpenTelekomCloud.
---

# opentelekomcloud_evs_recycle_bin_volume_v3

Reads an existing recycled EVS disk without recovering or permanently deleting it.
A missing disk produces an error.

See the [API reference](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/recycle_bin_management/querying_details_about_an_evs_disk_in_the_recycle_bin.html).

## Example Usage

```hcl
variable "volume_id" {}

data "opentelekomcloud_evs_recycle_bin_volume_v3" "disk" {
  volume_id = var.volume_id
}
```

## Argument Reference

* `volume_id` - (Required, String) ID of the disk in the recycle bin.

## Attribute Reference

* `id` - The recycled disk ID.
* `name` - Disk name.
* `description` - Disk description.
* `status` - Disk status.
* `multiattach` - Whether the disk is shared, represented as a string such as
  `"true"` or `"false"` for either API response representation.
* `size` - Disk size in GiB.
* `metadata` - Map of disk metadata. String values are preserved directly; other
  JSON values are represented as compact JSON strings.
* `bootable` - Whether the disk is bootable, as returned by the API.
* `tags` - Map of disk tags.
* `availability_zone` - Disk availability zone.
* `created_at` - Disk creation time.
* `service_type` - Service to which the disk belongs.
* `updated_at` - Last update time.
* `volume_type` - Disk type.
* `enterprise_project_id` - Enterprise project ID.
* `plan_delete_at` - Estimated permanent deletion time.
* `pre_deleted_at` - Time the disk entered the recycle bin.
* `volume_image_metadata` - Image metadata. Strings are preserved directly;
  objects are represented as compact JSON strings.
* `wwn` - Disk unique identifier.
* `region` - Region of the disk.
* `attachments` - List of attachment records with `attached_at`, `attachment_id`,
  `device`, `host_name`, `id`, `server_id`, and `volume_id`.

Timestamps are preserved in the API's format. Optional absent fields are empty
in Terraform state.
