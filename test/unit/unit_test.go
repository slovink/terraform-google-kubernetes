//go:build unit

package unit

import (
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKubernetesPlan(t *testing.T) {
	project := strings.TrimSpace(os.Getenv("GOOGLE_PROJECT"))
	if project == "" {
		t.Fatal("GOOGLE_PROJECT set karo")
	}

	network := strings.TrimSpace(os.Getenv("GOOGLE_NETWORK"))
	if network == "" {
		t.Fatal("GOOGLE_NETWORK set karo")
	}

	subnetwork := strings.TrimSpace(os.Getenv("GOOGLE_SUBNETWORK"))
	if subnetwork == "" {
		t.Fatal("GOOGLE_SUBNETWORK set karo")
	}

	opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../../",

		Vars: map[string]interface{}{
			"name":         "ut-" + strings.ToLower(random.UniqueId()),
			"environment": "unit",
			"project_id":   project,
			"region":       "asia-northeast1",
			"location":     "asia-northeast1",
			"network":      network,
			"subnetwork":   subnetwork,
		},
	})

	// Init + plan only. No apply, so resources are not created.
	plan := terraform.InitAndPlanAndShowWithStruct(t, opts)

	counts := map[string]int{}

	for _, res := range plan.ResourcePlannedValuesMap {
		counts[res.Type]++
	}

	t.Logf("planned resources: %v", counts)

	require.Greater(
		t,
		counts["google_container_cluster"],
		0,
		"GKE cluster plan me nahi hai",
	)

	require.Greater(
		t,
		counts["google_container_node_pool"],
		0,
		"GKE node pool plan me nahi hai",
	)

	assert.GreaterOrEqual(
		t,
		counts["google_container_cluster"],
		1,
	)
}