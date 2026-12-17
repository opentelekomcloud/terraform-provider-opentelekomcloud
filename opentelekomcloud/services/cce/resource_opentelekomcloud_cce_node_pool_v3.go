package cce

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/nodepools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/nodes"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/tags"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/fmterr"
)

const (
	createError = "error creating Open Telekom Cloud CCE Node Pool: %w"
	setError    = "error setting %s for CCE Node Pool: %w"
)

func ResourceCCENodePoolV3() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceCCENodePoolV3Create,
		ReadContext:   resourceCCENodePoolV3Read,
		UpdateContext: resourceCCENodePoolV3Update,
		DeleteContext: resourceCCENodePoolV3Delete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),

			// used for cluster waiting
			Default: schema.DefaultTimeout(15 * time.Minute),
		},

		Importer: &schema.ResourceImporter{
			StateContext: common.ImportByPath("cluster_id", "id"),
		},

		CustomizeDiff: common.MultipleCustomizeDiffs(
			common.ValidateVolumeType("root_volume.*.volumetype"),
			common.ValidateVolumeType("data_volumes.*.volumetype"),
			common.ValidateSubnet("subnet_id"),
		),

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"flavor": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"cluster_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"availability_zone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Default:  "random",
			},
			"os": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"root_volume": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"size": {
							Type:         schema.TypeInt,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validation.IntBetween(0xa, 0x8000),
						},
						"volumetype": {
							Type:             schema.TypeString,
							Required:         true,
							ForceNew:         true,
							ValidateDiagFunc: common.ValidateDiskType,
						},
						"kms_id": {
							Type:        schema.TypeString,
							Optional:    true,
							ForceNew:    true,
							DefaultFunc: schema.EnvDefaultFunc("OS_KMS_ID", nil),
						},
						"extend_param": {
							Type:       schema.TypeString,
							Optional:   true,
							ForceNew:   true,
							Deprecated: "use extend_params instead",
						},
						"extend_params": {
							Type:     schema.TypeMap,
							Optional: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					}},
			},
			"data_volumes": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"size": {
							Type:         schema.TypeInt,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validation.IntBetween(0x64, 0x8000),
						},
						"volumetype": {
							Type:             schema.TypeString,
							Required:         true,
							ForceNew:         true,
							ValidateDiagFunc: common.ValidateDiskType,
						},
						"kms_id": {
							Type:        schema.TypeString,
							Optional:    true,
							ForceNew:    true,
							DefaultFunc: schema.EnvDefaultFunc("OS_KMS_ID", nil),
						},
						"extend_param": {
							Type:       schema.TypeString,
							Optional:   true,
							ForceNew:   true,
							Deprecated: "use extend_params instead",
						},
						"extend_params": {
							Type:     schema.TypeMap,
							Optional: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					}},
			},
			"storage": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: common.ValidateJsonString,
				StateFunc: func(v interface{}) string {
					jsonString, _ := common.NormalizeJsonString(v)
					return jsonString
				},
			},
			"initial_node_count": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"k8s_tags": {
				Type:         schema.TypeMap,
				Optional:     true,
				Computed:     true,
				ValidateFunc: common.ValidateK8sTagsMap,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"user_tags": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"taints": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"value": {
							Type:     schema.TypeString,
							Required: true,
						},
						"effect": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validation.StringInSlice([]string{
								"NoSchedule", "PreferNoSchedule", "NoExecute",
							}, false),
						},
					}},
			},
			"runtime": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				ValidateFunc: validation.StringInSlice([]string{
					"docker", "containerd",
				}, false),
			},
			"hostname_config_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				ValidateFunc: validation.StringInSlice([]string{
					"privateIp", "cceNodeName",
				}, false),
			},
			"key_pair": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"password", "key_pair"},
			},
			"password": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Sensitive:    true,
				ExactlyOneOf: []string{"password", "key_pair"},
			},
			"subnet_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"preinstall": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				StateFunc: common.GetHashOrEmpty,
				ForceNew:  true,
			},
			"postinstall": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				StateFunc: common.GetHashOrEmpty,
				ForceNew:  true,
			},
			"max_pods": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"agency_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"docker_base_size": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"docker_lvm_config_override": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"scale_enable": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"min_node_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"max_node_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"scale_down_cooldown_time": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"priority": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"server_group_reference": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"security_group_ids": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"extension_scale_groups": resourceCCENodePoolExtensionScaleGroupsSchema(),
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceCCENodePoolExtensionScaleGroupsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"metadata": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"name": {
								Type:     schema.TypeString,
								Required: true,
							},
							"uid": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"spec": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"flavor": {
								Type:     schema.TypeString,
								Optional: true,
								Computed: true,
							},
							"az": {
								Type:     schema.TypeString,
								Optional: true,
								Computed: true,
							},
							"capacity_reservation_specification": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"id": {
											Type:     schema.TypeString,
											Optional: true,
											Computed: true,
										},
										"preference": {
											Type:     schema.TypeString,
											Optional: true,
											Computed: true,
											ValidateFunc: validation.StringInSlice([]string{
												"none", "targeted",
											}, false),
										},
									},
								},
							},
							"autoscaling": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"enable": {
											Type:     schema.TypeBool,
											Optional: true,
											Computed: true,
										},
										"extension_priority": {
											Type:     schema.TypeInt,
											Optional: true,
											Computed: true,
										},
										"min_node_count": {
											Type:     schema.TypeInt,
											Optional: true,
											Computed: true,
										},
										"max_node_count": {
											Type:     schema.TypeInt,
											Optional: true,
											Computed: true,
										},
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

func resourceCCENodePoolExtensionScaleGroups(d *schema.ResourceData) []nodepools.ExtensionScaleGroup {
	groups, _ := d.Get("extension_scale_groups").([]interface{})
	oldGroups, _ := d.GetChange("extension_scale_groups")
	return expandCCENodePoolExtensionScaleGroups(groups, extensionScaleGroupUIDs(oldGroups))
}

func extensionScaleGroupUIDs(raw interface{}) map[string]string {
	result := make(map[string]string)
	groups, ok := raw.([]interface{})
	if !ok {
		return result
	}
	for _, group := range groups {
		name, _ := common.PathSearch("metadata[0].name", group, "").(string)
		uid, _ := common.PathSearch("metadata[0].uid", group, "").(string)
		if name != "" && uid != "" {
			result[name] = uid
		}
	}
	return result
}

func expandCCENodePoolExtensionScaleGroups(raw []interface{}, oldUIDs map[string]string) []nodepools.ExtensionScaleGroup {
	result := make([]nodepools.ExtensionScaleGroup, 0, len(raw))
	for _, item := range raw {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		result = append(result, nodepools.ExtensionScaleGroup{
			Metadata: expandCCENodePoolExtensionScaleGroupMetadata(group["metadata"], oldUIDs),
			Spec:     expandCCENodePoolExtensionScaleGroupSpec(group["spec"]),
		})
	}
	return result
}

func expandCCENodePoolExtensionScaleGroupMetadata(raw interface{}, oldUIDs map[string]string) *nodepools.ExtensionScaleGroupMetadata {
	metadata := firstExtensionScaleGroupBlock(raw)
	if metadata == nil {
		return nil
	}

	name, _ := metadata["name"].(string)
	uid, _ := metadata["uid"].(string)
	if uid == "" {
		uid = oldUIDs[name]
	}
	return &nodepools.ExtensionScaleGroupMetadata{Uid: uid, Name: name}
}

func expandCCENodePoolExtensionScaleGroupSpec(raw interface{}) *nodepools.ExtensionScaleGroupSpec {
	spec := firstExtensionScaleGroupBlock(raw)
	if spec == nil {
		return nil
	}

	result := &nodepools.ExtensionScaleGroupSpec{
		Flavor: spec["flavor"].(string),
		Az:     spec["az"].(string),
	}
	if capacity := firstExtensionScaleGroupBlock(spec["capacity_reservation_specification"]); capacity != nil {
		result.CapacityReservationSpecification = &nodepools.CapacityReservationSpecification{
			ID:         capacity["id"].(string),
			Preference: capacity["preference"].(string),
		}
	}
	if autoscaling := firstExtensionScaleGroupBlock(spec["autoscaling"]); autoscaling != nil {
		result.Autoscaling = &nodepools.ScaleGroupAutoscaling{
			Enable:            autoscaling["enable"].(bool),
			ExtensionPriority: autoscaling["extension_priority"].(int),
			MinNodeCount:      autoscaling["min_node_count"].(int),
			MaxNodeCount:      autoscaling["max_node_count"].(int),
		}
	}
	return result
}

func firstExtensionScaleGroupBlock(raw interface{}) map[string]interface{} {
	blocks, ok := raw.([]interface{})
	if !ok || len(blocks) == 0 || blocks[0] == nil {
		return nil
	}
	block, _ := blocks[0].(map[string]interface{})
	return block
}

func flattenCCENodePoolExtensionScaleGroups(groups []nodepools.ExtensionScaleGroup) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(groups))
	for _, group := range groups {
		flattened := map[string]interface{}{}
		if group.Metadata != nil {
			flattened["metadata"] = []map[string]interface{}{{
				"name": group.Metadata.Name,
				"uid":  group.Metadata.Uid,
			}}
		}
		if group.Spec != nil {
			spec := map[string]interface{}{
				"flavor": group.Spec.Flavor,
				"az":     group.Spec.Az,
			}
			if group.Spec.CapacityReservationSpecification != nil {
				spec["capacity_reservation_specification"] = []map[string]interface{}{{
					"id":         group.Spec.CapacityReservationSpecification.ID,
					"preference": group.Spec.CapacityReservationSpecification.Preference,
				}}
			}
			if group.Spec.Autoscaling != nil {
				spec["autoscaling"] = []map[string]interface{}{{
					"enable":             group.Spec.Autoscaling.Enable,
					"extension_priority": group.Spec.Autoscaling.ExtensionPriority,
					"min_node_count":     group.Spec.Autoscaling.MinNodeCount,
					"max_node_count":     group.Spec.Autoscaling.MaxNodeCount,
				}}
			}
			flattened["spec"] = []map[string]interface{}{spec}
		}
		result = append(result, flattened)
	}
	return result
}

func sortCCENodePoolExtensionScaleGroups(d *schema.ResourceData, groups []map[string]interface{}) []map[string]interface{} {
	raw, ok := d.GetOk("extension_scale_groups")
	if !ok {
		return groups
	}

	byName := make(map[string]map[string]interface{}, len(groups))
	for _, group := range groups {
		name, _ := common.PathSearch("metadata[0].name", group, "").(string)
		byName[name] = group
	}

	result := make([]map[string]interface{}, 0, len(groups))
	for _, configured := range raw.([]interface{}) {
		name, _ := common.PathSearch("metadata[0].name", configured, "").(string)
		if group, found := byName[name]; found {
			result = append(result, group)
			delete(byName, name)
		}
	}
	for _, group := range groups {
		name, _ := common.PathSearch("metadata[0].name", group, "").(string)
		if _, found := byName[name]; found {
			result = append(result, group)
			delete(byName, name)
		}
	}
	return result
}

func resourceCCENodePoolUserTags(d *schema.ResourceData) []tags.ResourceTag {
	tagRaw := d.Get("user_tags").(map[string]interface{})
	return common.ExpandResourceTags(tagRaw)
}

func resourceCCENodePoolV3Create(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := common.ClientFromCtx(ctx, keyClientV3, func() (*golangsdk.ServiceClient, error) {
		return config.CceV3Client(config.GetRegion(d))
	})
	if err != nil {
		return fmterr.Errorf(cceClientError, err)
	}

	var base64PreInstall, base64PostInstall string
	if v, ok := d.GetOk("preinstall"); ok {
		base64PreInstall = common.InstallScriptEncode(v.(string))
	}
	if v, ok := d.GetOk("postinstall"); ok {
		base64PostInstall = common.InstallScriptEncode(v.(string))
	}
	var loginSpec nodes.LoginSpec
	if common.HasFilledOpt(d, "key_pair") {
		loginSpec = nodes.LoginSpec{SshKey: d.Get("key_pair").(string)}
	}
	if common.HasFilledOpt(d, "password") {
		loginSpec = nodes.LoginSpec{
			UserPassword: nodes.UserPassword{
				Username: "root",
				Password: d.Get("password").(string),
			},
		}
	}

	createOpts := nodepools.CreateOpts{
		Kind:       "NodePool",
		ApiVersion: "v3",
		Metadata: nodepools.CreateMetaData{
			Name: d.Get("name").(string),
		},
		Spec: nodepools.CreateSpec{
			Type:                 "vm",
			InitialNodeCount:     d.Get("initial_node_count").(int),
			ExtensionScaleGroups: resourceCCENodePoolExtensionScaleGroups(d),
			Autoscaling: nodepools.AutoscalingSpec{
				Enable:                d.Get("scale_enable").(bool),
				MinNodeCount:          d.Get("min_node_count").(int),
				MaxNodeCount:          d.Get("max_node_count").(int),
				ScaleDownCooldownTime: d.Get("scale_down_cooldown_time").(int),
				Priority:              d.Get("priority").(int),
			},
			NodeManagement: nodepools.NodeManagementSpec{
				ServerGroupReference: d.Get("server_group_reference").(string),
			},
			CustomSecurityGroupIds: common.ExpandToStringList(d.Get("security_group_ids").([]interface{})),
			NodeTemplate: nodes.Spec{
				Flavor:      d.Get("flavor").(string),
				Az:          d.Get("availability_zone").(string),
				Os:          d.Get("os").(string),
				Login:       loginSpec,
				RootVolume:  resourceCCERootVolume(d),
				DataVolumes: resourceCCEDataVolume(d),
				Count:       1,
				NodeNicSpec: nodes.NodeNicSpec{
					PrimaryNic: nodes.PrimaryNic{
						SubnetId: d.Get("subnet_id").(string),
					},
				},
				ExtendParam: nodes.ExtendParam{
					MaxPods:                 d.Get("max_pods").(int),
					PreInstall:              base64PreInstall,
					PostInstall:             base64PostInstall,
					DockerBaseSize:          d.Get("docker_base_size").(int),
					DockerLVMConfigOverride: d.Get("docker_lvm_config_override").(string),
					AgencyName:              d.Get("agency_name").(string),
				},
				Taints:   resourceCCENodeTaints(d),
				K8sTags:  resourceCCENodeK8sTags(d),
				UserTags: resourceCCENodePoolUserTags(d),
			},
		},
	}

	if storageJsonRaw, ok := d.GetOk("storage"); ok {
		var storage nodes.Storage
		err = json.Unmarshal([]byte(storageJsonRaw.(string)), &storage)
		if err != nil {
			return fmterr.Errorf("error unmarshalling flavor json %s", err)
		}
		createOpts.Spec.NodeTemplate.Storage = &storage
	}

	if v, ok := d.GetOk("runtime"); ok {
		createOpts.Spec.NodeTemplate.Runtime = nodes.RuntimeSpec{
			Name: v.(string),
		}
	}

	createOpts.Spec.NodeTemplate.HostNameConfig = resourceCCENodeHostnameConfig(d)

	clusterID := d.Get("cluster_id").(string)
	clusterStateConf := &resource.StateChangeConf{
		Target:     []string{"Available"},
		Refresh:    waitForClusterAvailable(client, clusterID),
		Timeout:    d.Timeout(schema.TimeoutDefault),
		Delay:      15 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	if _, err := clusterStateConf.WaitForStateContext(ctx); err != nil {
		return fmterr.Errorf("error waiting for cluster to be available: %w", err)
	}

	log.Printf("[DEBUG] Create Options: %#v", createOpts)
	pool, err := nodepools.Create(client, clusterID, createOpts)
	switch err.(type) {
	case golangsdk.ErrDefault403:
		if _, err := clusterStateConf.WaitForStateContext(ctx); err != nil {
			return fmterr.Errorf("error waiting for cluster to be available: %w", err)
		}
		retried, err := nodepools.Create(client, clusterID, createOpts)
		if err != nil {
			return fmterr.Errorf(createError, err)
		}
		pool = retried
	case nil:
		break
	default:
		return fmterr.Errorf(createError, err)
	}
	d.SetId(pool.Metadata.Id)

	stateConf := &resource.StateChangeConf{
		Pending:      []string{"Synchronizing", "Synchronized"},
		Target:       []string{""},
		Refresh:      waitForCceNodePoolActive(client, clusterID, d.Id()),
		Timeout:      d.Timeout(schema.TimeoutCreate),
		Delay:        120 * time.Second,
		PollInterval: 20 * time.Second,
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmterr.Errorf(createError, err)
	}

	clientCtx := common.CtxWithClient(ctx, client, keyClientV3)
	return resourceCCENodePoolV3Read(clientCtx, d, meta)
}

func resourceCCENodePoolV3Read(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := common.ClientFromCtx(ctx, keyClientV3, func() (*golangsdk.ServiceClient, error) {
		return config.CceV3Client(config.GetRegion(d))
	})
	if err != nil {
		return fmterr.Errorf(cceClientError, err)
	}

	clusterID := d.Get("cluster_id").(string)
	s, err := nodepools.Get(client, clusterID, d.Id())
	if err != nil {
		return common.CheckDeletedDiag(d, err, "CCE Node Pool")
	}

	rootVolume := []map[string]interface{}{
		{
			"size":          s.Spec.NodeTemplate.RootVolume.Size,
			"volumetype":    s.Spec.NodeTemplate.RootVolume.VolumeType,
			"extend_params": s.Spec.NodeTemplate.RootVolume.ExtendParam,
			"extend_param":  "",
		},
	}
	if s.Spec.NodeTemplate.RootVolume.Metadata != nil {
		rootVolume[0]["kms_id"] = s.Spec.NodeTemplate.RootVolume.Metadata["__system__cmkid"]
	}

	mErr := multierror.Append(
		d.Set("name", s.Metadata.Name),
		d.Set("flavor", s.Spec.NodeTemplate.Flavor),
		d.Set("availability_zone", s.Spec.NodeTemplate.Az),
		d.Set("os", s.Spec.NodeTemplate.Os),
		d.Set("key_pair", s.Spec.NodeTemplate.Login.SshKey),
		d.Set("scale_enable", s.Spec.Autoscaling.Enable),
		d.Set("max_pods", s.Spec.NodeTemplate.ExtendParam.MaxPods),
		d.Set("postinstall", common.GetHashOrEmpty(s.Spec.NodeTemplate.ExtendParam.PostInstall)),
		d.Set("preinstall", common.GetHashOrEmpty(s.Spec.NodeTemplate.ExtendParam.PreInstall)),
		d.Set("subnet_id", s.Spec.NodeTemplate.NodeNicSpec.PrimaryNic.SubnetId),
		d.Set("security_group_ids", s.Spec.CustomSecurityGroupIds),
		d.Set("extension_scale_groups", sortCCENodePoolExtensionScaleGroups(d,
			flattenCCENodePoolExtensionScaleGroups(s.Spec.ExtensionScaleGroups))),
		d.Set("root_volume", rootVolume),
		d.Set("status", s.Status.Phase),
	)

	if s.Spec.NodeTemplate.Runtime.Name == "null" {
		if v, ok := d.GetOk("runtime"); ok {
			mErr = multierror.Append(mErr, d.Set("runtime", v.(string)))
		}
	} else {
		mErr = multierror.Append(mErr, d.Set("runtime", "docker"))
	}

	if s.Spec.NodeTemplate.Runtime.Name != "" {
		mErr = multierror.Append(mErr, d.Set("runtime", s.Spec.NodeTemplate.Runtime.Name))
	}

	if s.Spec.NodeTemplate.HostNameConfig.Type != "" {
		mErr = multierror.Append(mErr, d.Set("hostname_config_type", s.Spec.NodeTemplate.HostNameConfig.Type))
	}

	if s.Spec.Autoscaling.Enable {
		mErr = multierror.Append(mErr,
			d.Set("min_node_count", s.Spec.Autoscaling.MinNodeCount),
			d.Set("max_node_count", s.Spec.Autoscaling.MaxNodeCount),
			d.Set("scale_down_cooldown_time", s.Spec.Autoscaling.ScaleDownCooldownTime),
			d.Set("priority", s.Spec.Autoscaling.Priority),
		)
	}

	if err := mErr.ErrorOrNil(); err != nil {
		return fmterr.Errorf(setError, "attributes", mErr)
	}

	k8sTags := map[string]string{}
	for key, val := range s.Spec.NodeTemplate.K8sTags {
		if strings.Contains(key, "cce.cloud.com") {
			continue
		}
		k8sTags[key] = val
	}
	if err := d.Set("k8s_tags", k8sTags); err != nil {
		return fmterr.Errorf(setError, "k8s_tags", err)
	}

	if err := d.Set("user_tags", common.TagsToMap(s.Spec.NodeTemplate.UserTags)); err != nil {
		return fmterr.Errorf(setError, "user_tags", err)
	}

	var volumes []interface{}
	for _, pairObject := range s.Spec.NodeTemplate.DataVolumes {
		volume := map[string]interface{}{
			"size":          pairObject.Size,
			"volumetype":    pairObject.VolumeType,
			"extend_params": pairObject.ExtendParam,
			"extend_param":  "",
		}
		if pairObject.Metadata != nil {
			volume["kms_id"] = pairObject.Metadata["__system__cmkid"]
		}
		volumes = append(volumes, volume)
	}
	if err := d.Set("data_volumes", volumes); err != nil {
		return fmterr.Errorf(setError, "data_volumes", err)
	}

	return nil
}

func resourceCCENodePoolV3Update(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := common.ClientFromCtx(ctx, keyClientV3, func() (*golangsdk.ServiceClient, error) {
		return config.CceV3Client(config.GetRegion(d))
	})
	if err != nil {
		return fmterr.Errorf(cceClientError, err)
	}

	clusterID := d.Get("cluster_id").(string)

	// Get current node pool state from API to preserve values not changed by user
	currentPool, err := nodepools.Get(client, clusterID, d.Id())
	if err != nil {
		return fmterr.Errorf("error getting current CCE Node Pool state: %w", err)
	}

	base64PreInstall := currentPool.Spec.NodeTemplate.ExtendParam.PreInstall
	base64PostInstall := currentPool.Spec.NodeTemplate.ExtendParam.PostInstall

	if d.HasChange("preinstall") {
		base64PreInstall = ""
		if v, ok := d.GetOk("preinstall"); ok {
			base64PreInstall = common.InstallScriptEncode(v.(string))
		}
	}
	if d.HasChange("postinstall") {
		base64PostInstall = ""
		if v, ok := d.GetOk("postinstall"); ok {
			base64PostInstall = common.InstallScriptEncode(v.(string))
		}
	}
	var loginSpec nodes.LoginSpec
	if common.HasFilledOpt(d, "key_pair") {
		loginSpec = nodes.LoginSpec{SshKey: d.Get("key_pair").(string)}
	}
	if common.HasFilledOpt(d, "password") {
		loginSpec = nodes.LoginSpec{
			UserPassword: nodes.UserPassword{
				Username: "root",
				Password: d.Get("password").(string),
			},
		}
	}

	// Use current API value for initial_node_count unless explicitly changed by user.
	// This prevents unwanted scaling when autoscaler has modified the node count.
	// Reference: https://github.com/opentelekomcloud/terraform-provider-opentelekomcloud/issues/2249
	initialNodeCount := currentPool.Spec.InitialNodeCount
	if d.HasChange("initial_node_count") {
		initialNodeCount = d.Get("initial_node_count").(int)
	}
	extensionScaleGroups := resourceCCENodePoolExtensionScaleGroups(d)

	updateOpts := nodepools.UpdateOpts{
		Metadata: nodepools.UpdateMetaData{
			Name: d.Get("name").(string),
		},
		Spec: nodepools.UpdateSpec{
			InitialNodeCount:     initialNodeCount,
			ExtensionScaleGroups: &extensionScaleGroups,
			Autoscaling: nodepools.UpdateAutoscalingSpec{
				Enable:                d.Get("scale_enable").(bool),
				MinNodeCount:          d.Get("min_node_count").(int),
				MaxNodeCount:          d.Get("max_node_count").(int),
				ScaleDownCooldownTime: d.Get("scale_down_cooldown_time").(int),
				Priority:              d.Get("priority").(int),
			},
			NodeTemplate: nodes.Spec{
				Flavor:      d.Get("flavor").(string),
				Az:          d.Get("availability_zone").(string),
				Os:          d.Get("os").(string),
				Login:       loginSpec,
				RootVolume:  resourceCCERootVolume(d),
				DataVolumes: resourceCCEDataVolume(d),
				Count:       1,
				NodeNicSpec: nodes.NodeNicSpec{
					PrimaryNic: nodes.PrimaryNic{
						SubnetId: d.Get("subnet_id").(string),
					},
				},
				ExtendParam: nodes.ExtendParam{
					MaxPods:                 d.Get("max_pods").(int),
					PreInstall:              base64PreInstall,
					PostInstall:             base64PostInstall,
					DockerBaseSize:          d.Get("docker_base_size").(int),
					DockerLVMConfigOverride: d.Get("docker_lvm_config_override").(string),
					AgencyName:              d.Get("agency_name").(string),
				},
				HostNameConfig: currentPool.Spec.NodeTemplate.HostNameConfig,
				Taints:         resourceCCENodeTaints(d),
				K8sTags:        resourceCCENodeK8sTags(d),
				UserTags:       resourceCCENodePoolUserTags(d),
			},
		},
	}

	_, err = nodepools.Update(client, clusterID, d.Id(), updateOpts)
	if err != nil {
		return fmterr.Errorf("error updating Open Telekom Cloud CCE Node Pool: %w", err)
	}

	stateConf := &resource.StateChangeConf{
		Pending:    []string{"Synchronizing", "Synchronized"},
		Target:     []string{""},
		Refresh:    waitForCceNodePoolActive(client, clusterID, d.Id()),
		Timeout:    d.Timeout(schema.TimeoutCreate),
		Delay:      15 * time.Second,
		MinTimeout: 5 * time.Second,
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmterr.Errorf("error waiting for Open Telekom Cloud CCE Node Pool to update: %w", err)
	}

	clientCtx := common.CtxWithClient(ctx, client, keyClientV3)
	return resourceCCENodePoolV3Read(clientCtx, d, meta)
}

func resourceCCENodePoolV3Delete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	config := meta.(*cfg.Config)
	client, err := common.ClientFromCtx(ctx, keyClientV3, func() (*golangsdk.ServiceClient, error) {
		return config.CceV3Client(config.GetRegion(d))
	})
	if err != nil {
		return fmterr.Errorf(cceClientError, err)
	}

	clusterID := d.Get("cluster_id").(string)

	if err := nodepools.Delete(client, clusterID, d.Id()); err != nil {
		return fmterr.Errorf("error deleting Open Telekom Cloud CCE Node Pool: %w", err)
	}

	stateConf := &resource.StateChangeConf{
		Pending:      []string{"Deleting"},
		Target:       []string{"Deleted"},
		Refresh:      waitForCceNodePoolDelete(client, clusterID, d.Id()),
		Timeout:      d.Timeout(schema.TimeoutDelete),
		Delay:        60 * time.Second,
		PollInterval: 20 * time.Second,
	}

	_, err = stateConf.WaitForStateContext(ctx)
	if err != nil {
		return fmterr.Errorf("error waiting for Open Telekom Cloud CCE Node Pool to be deleted: %w", err)
	}

	d.SetId("")
	return nil
}

func waitForCceNodePoolActive(cceClient *golangsdk.ServiceClient, clusterId, nodePoolId string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		n, err := nodepools.Get(cceClient, clusterId, nodePoolId)
		if err != nil {
			return nil, "", err
		}
		return n, n.Status.Phase, nil
	}
}

func waitForCceNodePoolDelete(cceClient *golangsdk.ServiceClient, clusterID, nodePoolID string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		log.Printf("[DEBUG] Attempting to delete Open Telekom Cloud CCE Node Pool %s.\n", nodePoolID)

		r, err := nodepools.Get(cceClient, clusterID, nodePoolID)

		if err != nil {
			if _, ok := err.(golangsdk.ErrDefault404); ok {
				log.Printf("[DEBUG] Successfully deleted Open Telekom Cloud CCE Node Pool %s", nodePoolID)
				return r, "Deleted", nil
			}
			return r, "Deleting", err
		}

		log.Printf("[DEBUG] Open Telekom Cloud Node Pool %s still available.\n", nodePoolID)
		return r, r.Status.Phase, nil
	}
}
