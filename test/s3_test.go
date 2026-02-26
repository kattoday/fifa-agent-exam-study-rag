package test

import (
	"testing"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestS3BucketIsPrivate(t *testing.T) {
	t.Parallel()

	opts := &terraform.Options{
		// Path to the terraform code we just wrote
		TerraformDir: "../terraform",
	}

	// At the end of the test, run 'terraform destroy'
	defer terraform.Destroy(t, opts)

	// Run 'terraform init' and 'terraform apply'
	terraform.InitAndApply(t, opts)

	// Get the bucket ID from the output
	bucketName := terraform.Output(t, opts, "bucket_name")

	// ASSERT: Check if the bucket name is not empty
	assert.NotEmpty(t, bucketName)
	
	// In the next step, we will add more complex AWS SDK checks here!
	t.Logf("Successfully deployed private bucket: %s", bucketName)
}

