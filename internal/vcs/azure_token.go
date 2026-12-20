package vcs

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// azureDevOpsScope is Azure DevOps's resource scope, as upstream requests it.
const azureDevOpsScope = "499b84ac-1321-427f-aa17-267ca6975798/.default"

// AzureManagedIdentityToken returns an Azure DevOps access token from Azure's
// default credential chain (environment, workload identity, managed identity,
// Azure CLI). Tests replace it to exercise managed-identity connections without
// Azure credentials.
var AzureManagedIdentityToken = defaultAzureManagedIdentityToken

var (
	azureCredentialOnce sync.Once
	azureCredential     *azidentity.DefaultAzureCredential
	azureCredentialErr  error
)

func defaultAzureManagedIdentityToken(ctx context.Context) (string, error) {
	azureCredentialOnce.Do(func() {
		azureCredential, azureCredentialErr = azidentity.NewDefaultAzureCredential(nil)
	})
	if azureCredentialErr != nil {
		return "", fmt.Errorf("create Azure credential: %w", azureCredentialErr)
	}
	token, err := azureCredential.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{azureDevOpsScope},
	})
	if err != nil {
		return "", fmt.Errorf("get Azure DevOps token: %w", err)
	}
	if token.Token == "" {
		return "", errors.New("Azure credential returned an empty token")
	}
	return token.Token, nil
}
