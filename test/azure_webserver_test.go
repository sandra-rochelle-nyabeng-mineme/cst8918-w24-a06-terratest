package test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

var subscriptionID string = "87242c05-ced7-441c-a8a4-7634b66be81e"

func TestAzureLinuxVMCreation(t *testing.T) {
	os.Setenv("PATH", os.Getenv("PATH")+";C:\\Program Files\\Microsoft SDKs\\Azure\\CLI2\\wbin;C:\\Program Files\\Microsoft SDKs\\Azure\\CLI2\\bin")

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"labelPrefix": "nyab0008",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndApply(t, terraformOptions)

	vmName := terraform.Output(t, terraformOptions, "vm_name")
	resourceGroupName := terraform.Output(t, terraformOptions, "resource_group_name")

	// Test 1: Confirm VM exists
	t.Run("VMExists", func(t *testing.T) {
		exists := vmExists(t, vmName, resourceGroupName, subscriptionID)
		assert.True(t, exists, "VM %s should exist in resource group %s", vmName, resourceGroupName)
	})

	// Test 2: Confirm NIC exists and is connected to VM
	t.Run("NICConnectedToVM", func(t *testing.T) {
		nicConnected := nicExistsAndConnected(t, vmName, resourceGroupName, subscriptionID)
		assert.True(t, nicConnected, "VM %s should have a NIC connected", vmName)
	})

	// Test 3: Confirm VM is running correct Ubuntu version
	t.Run("UbuntuVersion", func(t *testing.T) {
		isCorrectUbuntu := vmRunsUbuntu(t, vmName, resourceGroupName, subscriptionID)
		assert.True(t, isCorrectUbuntu, "VM %s should be running Ubuntu", vmName)
	})
}

// Test 1: Check if VM exists
func vmExists(t *testing.T, vmName string, resourceGroupName string, subscriptionID string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--output", "none")
	err := cmd.Run()
	return err == nil
}

// Test 2: Check NIC exists and is connected to VM
func nicExistsAndConnected(t *testing.T, vmName string, resourceGroupName string, subscriptionID string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--query", "networkProfile.networkInterfaces",
		"--output", "tsv")

	output, err := cmd.Output()
	if err != nil {
		t.Logf("Error getting NIC info: %v", err)
		return false
	}

	result := strings.TrimSpace(string(output))
	t.Logf("NIC info: %s", result)
	return result != "" && result != "[]"
}

// Test 3: Check VM is running correct Ubuntu version
func vmRunsUbuntu(t *testing.T, vmName string, resourceGroupName string, subscriptionID string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--query", "storageProfile.imageReference.offer",
		"--output", "tsv")

	output, err := cmd.Output()
	if err != nil {
		t.Logf("Error getting OS info: %v", err)
		return false
	}

	result := strings.TrimSpace(string(output))
	t.Logf("OS offer: %s", result)
	return strings.Contains(strings.ToLower(result), "ubuntu")
}
