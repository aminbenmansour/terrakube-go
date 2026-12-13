package api

import (
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// TestOrganizationResourceMapsEveryRelationship guards the column-to-member
// mapping: the query returns sixteen arrays positionally, and a swapped scan
// would put one relationship's ids under another's name.
func TestOrganizationResourceMapsEveryRelationship(t *testing.T) {
	row := store.ListOrganizationRelationshipIDsRow{
		OrganizationID:            "org",
		Agent:                     []string{"agent"},
		Collection:                []string{"collection"},
		Globalvar:                 []string{"globalvar"},
		Job:                       []string{"job"},
		Module:                    []string{"module"},
		NotificationConfiguration: []string{"notification"},
		PolicyExemption:           []string{"exemption"},
		PolicySet:                 []string{"policy-set"},
		Project:                   []string{"project"},
		Provider:                  []string{"provider"},
		Ssh:                       []string{"ssh"},
		Tag:                       []string{"tag"},
		Team:                      []string{"team"},
		Template:                  []string{"template"},
		Vcs:                       []string{"vcs"},
		Workspace:                 []string{"workspace"},
	}

	resource := organizationResource(store.Organization{ID: "org"}, row)
	for relationship, id := range map[string]string{
		"agent": "agent", "collection": "collection", "globalvar": "globalvar",
		"job": "job", "module": "module", "notificationConfiguration": "notification",
		"policyExemption": "exemption", "policySet": "policy-set", "project": "project",
		"provider": "provider", "ssh": "ssh", "tag": "tag", "team": "team",
		"template": "template", "vcs": "vcs", "workspace": "workspace",
	} {
		ids := resource.Relationships[relationship].DataList
		if len(ids) != 1 || ids[0].ID != id {
			t.Errorf("%s = %v, want %s", relationship, ids, id)
		}
	}
}
