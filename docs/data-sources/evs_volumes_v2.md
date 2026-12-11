---
subcategory: "Elastic Volume Service (EVS)"
layout: "opentelekomcloud"
page_title: "OpenTelekomCloud: opentelekomcloud_evs_volumes_v2"
sidebar_current: "docs-opentelekomcloud-datasource-evs-volumes-v2"
description: |-
  Get details about EVS volumes from OpenTelekomCloud
---

# opentelekomcloud_evs_volumes_v2

Use this data source to query the detailed information list of the EVS disks within OpenTelekomCloud.

## Example Usage

```hcl
variable "target_server" {}

data "opentelekomcloud_evs_volumes_v2" "test" {
  server_id = var.target_server
}
```

## Argument Reference

The following arguments are supported:

* `volume_id` - (Optional, String) Specifies the ID for the disk.

* `name` - (Optional, String) Specifies the name for the disks. This field will undergo a fuzzy matching query, the
  query result is for all disks whose names contain this value.

* `volume_type_id` - (Optional, String) Specifies the type ID for the disks.

* `availability_zone` - (Optional, String) Specifies the availability zone for the disks.

* `shareable` - (Optional, Bool) Specifies whether the disk is shareable.

* `server_id` - (Optional, String) Specifies the server ID to which the disks are attached.

* `status` - (Optional, String) Specifies the disk status. The valid values are as following:
  + **FREEZED**
  + **BIND_ERROR**
  + **BINDING**
  + **PENDING_DELETE**
  + **PENDING_CREATE**
  + **NOTIFYING**
  + **NOTIFY_DELETE**
  + **PENDING_UPDATE**
  + **DOWN**
  + **ACTIVE**
  + **ELB**
  + **ERROR**
  + **VPN**

* `tags` - (Optional, Map) Specifies the included key/value pairs which associated with the desired disk.

* `enterprise_project_id` - (Optional, String) Enterprise-project filter.
  Use `all_granted_eps` to query all enterprise projects within your permission scope.
* `volume_ids` - (Optional, List of String) Up to 60 disk IDs. When both this and
  `volume_id` are supplied, the API gives precedence to this list.
* `metadata` - (Optional, String) Opaque disk-metadata query filter passed to the SDK.
* `dedicated_storage_id`, `dedicated_storage_name` - (Optional, String) Dedicated
  storage-pool filters; ID matches exactly and name matches fuzzily.
* `service_type` - (Optional, String) Service filter; the reviewed API supports `EVS`.
* `sort_key` - (Optional, String) `id`, `status`, `size`, or `created_at`.
* `sort_dir` - (Optional, String) `asc` or `desc`.
* `limit` - (Optional, Integer) Page limit, between 1 and 1000.
* `offset` - (Optional, Integer) Nonnegative query offset; zero is omitted by the SDK.
* `marker` - (Optional, String) Disk ID after which to query.

The approved SDK returns the selected page as a disk slice. This data source
does not add automatic pagination or expose the API's global count/link envelope.
Existing client-side tag filtering and hash-based ID behavior are unchanged.
The existing SDK's non-pointer `shareable` filter omits `false`, so explicitly
setting `shareable = false` does not filter out shared disks.

See [Querying Details About All EVS Disks](https://docs.otc.t-systems.com/elastic-volume-service/api-ref/apis_recommended/disk_management/querying_details_about_all_evs_disks.html).

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - A data source ID in hashcode format.

* `volumes` - The detailed information of the disks. Structure is documented below.

The `volumes` block supports:

* `id` - The data source ID of EVS disk, in UUID format.

* `attachments` - The disk attachment information. Structure is documented below.

* `availability_zone` - The availability zone of the disk.

* `bootable` - Whether the disk is bootable.

* `description` - The disk description.

* `volume_type` - The disk type. Valid values are as follows:
  + **SAS**: High I/O type.
  + **SSD**: Ultra-high I/O type.
  + **GPSSD**: General purpose SSD type.
  + **ESSD**: Extreme SSD type.
  + **GPSSD2**: General purpose SSD V2 type.
  + **ESSD2**: Extreme SSD V2 type.

* `name` - The disk name.

* `service_type` - The service type, such as EVS, DSS or DESS.

* `shareable` - Whether the disk is shareable.

* `size` - The disk size, in GB.

* `status` - The disk status.

* `create_at` - The time when the disk was created.

* `update_at` - The time when the disk was updated.

* `tags` - The disk tags.

* `wwn` - The unique identifier used when attaching the disk.

* `enterprise_project_id` - The disk's enterprise project.
* `serial_number` - Disk serial number when returned.
* `snapshot_id` - The source snapshot ID.
* `project_id` - The tenant/project ID.
* `dedicated_storage_id`, `dedicated_storage_name` - The disk's storage pool.
* `volume_image_metadata` - Read-only image metadata.
* `metadata` - Read-only typed SDK disk metadata. Legacy billing/attachment
  fields are retained although not described in the reviewed OTC documentation;
  absent typed fields are represented as empty strings.
* `links` - Disk links, each containing `href` and `rel`.
* `iops`, `throughput` - Optional single-element lists, each containing `id`,
  `frozened` and `total_val`. Absent/null API objects produce empty lists;
  false and zero values are preserved.

The `attachments` block supports:

* `id` - The ID of the attached resource in UUID format.

* `attached_at` - The time when the disk was attached.

* `attached_mode` - The ID of the attachment information.

* `device_name` - The device name to which the disk is attached.

* `server_id` - The ID of the server to which the disk is attached.

* `volume_id` - The attached disk ID.
* `resource_id` - The SDK's attached resource/disk ID. Existing `id` still maps
  to `attachment_id` and is not renamed.
* `host_name` - The host housing the attached server.
