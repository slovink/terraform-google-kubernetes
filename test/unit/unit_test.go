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
	t.Parallel()

	project := strings.TrimSpace(os.Getenv("GOOGLE_PROJECT"))
	require.NotEmpty(t, project, "GOOGLE_PROJECT set karo")

	network := strings.TrimSpace(os.Getenv("GOOGLE_NETWORK"))
	require.NotEmpty(t, network, "GOOGLE_NETWORK set karo")

	subnetwork := strings.TrimSpace(os.Getenv("GOOGLE_SUBNETWORK"))
	require.NotEmpty(t, subnetwork, "GOOGLE_SUBNETWORK set karo")

	name := "ut-" + strings.ToLower(random.UniqueId())

	opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../../_example",

		Vars: map[string]interface{}{
			"name":         name,
			"environment":   "unit",
			"project_id":   project,
			"region":       "asia-northeast1",
			"location":     "asia-northeast1",
			"network":      network,
			"subnetwork":   subnetwork,
		},
	})

	// Init + Plan only. No resources are created.
	plan := terraform.InitAndPlanAndShowWithStruct(t, opts)

	counts := map[string]int{}

	for _, res := range plan.ResourcePlannedValuesMap {
		counts[res.Type]++
	}

	t.Logf("Planned resources: %v", counts)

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
		"GKE cluster kam se kam 1 hona chahiye",
	)
}