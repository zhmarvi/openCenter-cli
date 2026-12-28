package gitops

import (
	"cmp"

	"github.com/opencenter-cloud/opencenter-cli/internal/config/services"
	"github.com/opencenter-cloud/opencenter-cli/internal/config/v2"
)

// kubernetesOIDCSettings resolves the settings shared by all Kubespray providers.
func kubernetesOIDCSettings(cfg v2.Config) v2.OIDCConfig {
	oidc := cfg.OpenCenter.Cluster.Kubernetes.OIDC
	identity := cfg.OpenCenter.Identity.OIDC
	headlamp, _ := cfg.OpenCenter.Services["headlamp"].(*services.HeadlampConfig)
	keycloak, _ := cfg.OpenCenter.Services["keycloak"].(*services.KeycloakConfig)
	bundled := identity.Enabled &&
		(identity.Source == "" || identity.Source == v2.OIDCSourceInternal) &&
		(identity.Provider == "" || identity.Provider == v2.OIDCProviderKeycloak) &&
		headlamp != nil && headlamp.Enabled && keycloak != nil && keycloak.Enabled

	if !oidc.Enabled && !bundled {
		return oidc
	}
	if oidc.Enabled {
		oidc.KubeOIDCURL = cmp.Or(oidc.KubeOIDCURL, oidc.IssuerURL)
		oidc.KubeOIDCClientID = cmp.Or(oidc.KubeOIDCClientID, oidc.ClientID)
		oidc.KubeOIDCUsernameClaim = cmp.Or(oidc.KubeOIDCUsernameClaim, oidc.UsernameClaim)
		oidc.KubeOIDCGroupsClaim = cmp.Or(oidc.KubeOIDCGroupsClaim, oidc.GroupsClaim)
	}
	if bundled && oidc.KubeOIDCURL == "" {
		host := cmp.Or(keycloak.Hostname, "auth."+cfg.OpenCenter.Cluster.ClusterFQDN)
		oidc.KubeOIDCURL = "https://" + host + "/realms/opencenter"
	}

	oidc.Enabled = true
	oidc.KubeOIDCClientID = cmp.Or(oidc.KubeOIDCClientID, "opencenter")
	// The pinned Kubespray module substitutes the Kubernetes CA when given an
	// empty path. Use the OS CA bundle for the bundled HTTPS issuer by default.
	oidc.KubeOIDCCAFile = cmp.Or(oidc.KubeOIDCCAFile, "/etc/ssl/certs/ca-certificates.crt")
	oidc.KubeOIDCUsernameClaim = cmp.Or(oidc.KubeOIDCUsernameClaim, "preferred_username")
	oidc.KubeOIDCUsernamePrefix = cmp.Or(oidc.KubeOIDCUsernamePrefix, "oidc:")
	oidc.KubeOIDCGroupsClaim = cmp.Or(oidc.KubeOIDCGroupsClaim, "groups")
	oidc.KubeOIDCGroupsPrefix = cmp.Or(oidc.KubeOIDCGroupsPrefix, "oidc:")
	return oidc
}
