package css

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/css/v1/clusters"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/css/v1/logs"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

func ResourceCssLogConfigurationV1() *schema.Resource {
	return &schema.Resource{
		CreateContext: createCssLogConfigurationV1,
		ReadContext:   readCssLogConfigurationV1,
		UpdateContext: updateCssLogConfigurationV1,
		DeleteContext: deleteCssLogConfigurationV1,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"cluster_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"bucket": {
				Type:     schema.TypeString,
				Required: true,
			},
			"agency": {
				Type:     schema.TypeString,
				Required: true,
			},
			"base_path": {
				Type:     schema.TypeString,
				Required: true,
			},
			"period": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
		},
	}
}

func createCssLogConfigurationV1(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.CssV1Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(clientError, err)
	}

	clusterID := d.Get("cluster_id").(string)
	d.SetId(clusterID)

	opts := logs.EnableLogsOpts{
		Agency:   d.Get("agency").(string),
		Bucket:   d.Get("bucket").(string),
		BasePath: d.Get("base_path").(string),
	}
	if err := logs.EnableLogs(client, clusterID, opts); err != nil {
		return fmterr.Errorf("error enabling log backup for CSS cluster %s: %w", clusterID, err)
	}
	if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutCreate)); err != nil {
		return diag.FromErr(err)
	}

	period := d.Get("period").(string)
	if period != "" {
		if err := logs.EnableAutomaticBackups(client, clusterID, logs.EnableAutomaticBackupOpts{Period: period}); err != nil {
			return fmterr.Errorf("error enabling automatic log backup for CSS cluster %s: %w", clusterID, err)
		}
		if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutCreate)); err != nil {
			return diag.FromErr(err)
		}
	}

	return readCssLogConfigurationV1(ctx, d, meta)
}

func readCssLogConfigurationV1(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.CssV1Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(clientError, err)
	}
	clusterID := d.Id()

	conf, err := logs.GetConfiguration(client, clusterID)
	if err != nil {
		return common.CheckDeletedDiag(d, err, "CSS log configuration")
	}

	// The API answers for clusters with logging never enabled; treat a
	// closed log switch as "resource deleted".
	if !conf.LogSwitch {
		log.Printf("[WARN] CSS log configuration for cluster %s is not enabled, removing from state", clusterID)
		d.SetId("")
		return nil
	}

	mErr := multierror.Append(
		d.Set("cluster_id", clusterID),
		d.Set("bucket", conf.ObsBucket),
		d.Set("agency", conf.Agency),
		d.Set("base_path", conf.BasePath),
	)
	if conf.AutoEnable {
		mErr = multierror.Append(mErr, d.Set("period", conf.Period))
	}

	if err := mErr.ErrorOrNil(); err != nil {
		return fmterr.Errorf("error setting CSS log configuration fields: %w", err)
	}
	return nil
}

func updateCssLogConfigurationV1(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.CssV1Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(clientError, err)
	}
	clusterID := d.Id()

	if d.HasChanges("bucket", "agency", "base_path") {
		opts := logs.UpdateLogConfigurationOpts{
			Agency:   d.Get("agency").(string),
			Bucket:   d.Get("bucket").(string),
			BasePath: d.Get("base_path").(string),
		}
		if err := logs.UpdateLogs(client, clusterID, opts); err != nil {
			return fmterr.Errorf("error updating log backup configuration of CSS cluster %s: %w", clusterID, err)
		}
		if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChange("period") {
		period := d.Get("period").(string)
		if period != "" {
			if err := logs.EnableAutomaticBackups(client, clusterID, logs.EnableAutomaticBackupOpts{Period: period}); err != nil {
				return fmterr.Errorf("error enabling automatic log backup for CSS cluster %s: %w", clusterID, err)
			}
		} else {
			if err := logs.DisableAutomaticBackups(client, clusterID); err != nil {
				return fmterr.Errorf("error disabling automatic log backup for CSS cluster %s: %w", clusterID, err)
			}
		}
		if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return diag.FromErr(err)
		}
	}

	return readCssLogConfigurationV1(ctx, d, meta)
}

func deleteCssLogConfigurationV1(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := config.CssV1Client(config.GetRegion(d))
	if err != nil {
		return fmterr.Errorf(clientError, err)
	}
	clusterID := d.Id()

	// automatic backup policy must be closed before the log switch itself
	conf, err := logs.GetConfiguration(client, clusterID)
	if err != nil {
		if _, ok := err.(golangsdk.ErrDefault404); ok {
			return nil
		}
		return fmterr.Errorf("error retrieving CSS log configuration of cluster %s: %w", clusterID, err)
	}
	if conf.AutoEnable {
		if err := logs.DisableAutomaticBackups(client, clusterID); err != nil {
			return fmterr.Errorf("error disabling automatic log backup for CSS cluster %s: %w", clusterID, err)
		}
		if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutDelete)); err != nil {
			return diag.FromErr(err)
		}
	}

	if err := logs.DisableLogs(client, clusterID); err != nil {
		if _, ok := err.(golangsdk.ErrDefault404); ok {
			return nil
		}
		return fmterr.Errorf("error disabling log backup for CSS cluster %s: %w", clusterID, err)
	}
	if err := waitCssClusterActive(client, clusterID, d.Timeout(schema.TimeoutDelete)); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// waitCssClusterActive waits until the cluster has no pending operation
// (all logging endpoints trigger a cluster restart/reconfiguration).
func waitCssClusterActive(client *golangsdk.ServiceClient, clusterID string, timeout time.Duration) error {
	if err := clusters.WaitForCluster(client, clusterID, int(timeout.Seconds())); err != nil {
		return fmt.Errorf("error waiting for CSS cluster %s to become active: %w", clusterID, err)
	}
	return nil
}
