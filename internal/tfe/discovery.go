package tfe

import (
	"encoding/json"
	"net/http"

	"github.com/aminbenmansour/terrakube-go/internal/clilogin"
)

// LoginBlock is the login.v1 stanza that tells the CLI how to run
// `terraform login` against this server.
func LoginBlock(deps Deps) map[string]any {
	if deps.TerraformLogin {
		// Upstream advertises the broker's own client and the whole
		// 10000-10010 loopback range, not the Dex client and two ports.
		return map[string]any{
			"client":      clilogin.ClientID,
			"grant_types": []string{"authz_code"},
			"authz":       deps.PublicURL + "/oauth/authorize",
			"token":       deps.PublicURL + "/oauth/token",
			"ports":       []int{clilogin.PortLow, clilogin.PortHigh},
		}
	}
	return map[string]any{
		"client": deps.DexClientID,
		"grant_types": []string{
			"authz_code", "openid", "profile", "email", "offline_access", "groups",
		},
		"authz": deps.DexIssuerURL + "/auth?scope=openid+profile+email+offline_access+groups",
		"token": deps.DexIssuerURL + "/token",
		"ports": []int{10000, 10001},
	}
}

// Discovery returns the /.well-known/terraform.json document. The state.v2
// entry intentionally points at /remote/state/v2/ to match upstream even
// though the CLI state backend is mounted at /tfstate/v1.
func Discovery(deps Deps) http.HandlerFunc {
	body := map[string]any{
		"login.v1":     LoginBlock(deps),
		"state.v2":     "/remote/state/v2/",
		"tfe.v2":       "/remote/tfe/v2/",
		"tfe.v2.1":     "/remote/tfe/v2/",
		"modules.v1":   "/terraform/modules/v1/",
		"providers.v1": "/terraform/providers/v1/",
	}
	return discoveryDocument(body)
}

// RegistryDiscovery returns the /.well-known/terraform.json a registry host
// serves, mirroring upstream's registry WellKnownWebServiceImpl: the module and
// provider protocols and the CLI login stanza, without the state and run
// protocols that only the API host serves.
func RegistryDiscovery(deps Deps) http.HandlerFunc {
	return discoveryDocument(map[string]any{
		"login.v1":     LoginBlock(deps),
		"modules.v1":   "/terraform/modules/v1/",
		"providers.v1": "/terraform/providers/v1/",
	})
}

func discoveryDocument(body map[string]any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(body)
	}
}
