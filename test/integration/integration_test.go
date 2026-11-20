//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestKubernetesCluster(t *testing.T) {
	project := strings.TrimSpace(os.Getenv("GOOGLE_PROJECT"))
	if project == "" {
		t.Fatal("GOOGLE_PROJECT environment variable is required")
	}

	network := strings.TrimSpace(os.Getenv("GOOGLE_NETWORK"))
	if network == "" {
		t.Fatal("GOOGLE_NETWORK environment variable is required")
	}

	subnetwork := strings.TrimSpace(os.Getenv("GOOGLE_SUBNETWORK"))
	if subnetwork == "" {
		t.Fatal("GOOGLE_SUBNETWORK environment variable is required")
	}

	clusterName := "it-" + strings.ToLower(random.UniqueId())

	opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../../",

		Vars: map[string]interface{}{
			"name":                          clusterName,
			"environment":                   "integration",
			"label_order":                   []string{"name", "environment"},
			"module_enabled":                true,
			"cluster_enabled":               true,
			"project_id":                    project,
			"region":                        "asia-northeast1",
			"location":                      "asia-northeast1",
			"network":                       network,
			"subnetwork":                    subnetwork,
			"remove_default_node_pool":      true,
			"initial_node_count":            1,
			"min_node_count":                1,
			"max_node_count":                1,
			"machine_type":                  "e2-medium",
			"disk_size_gb":                  20,
			"auto_repair":                   true,
			"auto_upgrade":                  true,
			"preemptible":                   true,
			"cluster_create_timeouts":       "30m",
			"cluster_delete_timeouts":       "30m",
		},
	})

	defer terraform.Destroy(t, opts)

	terraform.InitAndApply(t, opts)

	actualClusterName := terraform.Output(
		t, opts, "cluster_name",
	)
	clusterSelfLink := terraform.Output(
		t, opts, "self_link",
	)
	clusterLocation := terraform.Output(
		t, opts, "cluster_location",
	)
	nodePoolID := terraform.Output(
		t, opts, "node_id",
	)

	assert.NotEmpty(t, actualClusterName)
	assert.Contains(t, clusterSelfLink, "/clusters/")
	assert.Equal(t, "asia-northeast1", clusterLocation)
	assert.NotEmpty(t, nodePoolID)
}