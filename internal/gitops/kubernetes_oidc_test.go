package gitops

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/opencenter-cloud/opencenter-cli/internal/config/services"
	"github.com/opencenter-cloud/opencenter-cli/internal/config/v2"
	"github.com/stretchr/testify/require"
)

func TestRenderKubernetesOIDC(t *testing.T) {
	for _, provider := range []string{"openstack", "baremetal", "vmware"} {
		t.Run(provider, func(t *testing.T) {
			for _, mode := range []string{
				"bundled", "default-hostname", "headlamp-disabled", "keycloak-missing",
				"identity-disabled", "external-identity", "explicit", "explicit-overrides",
			} {
				t.Run(mode, func(t *testing.T) {
					cfg := mustNewGitOpsTestConfig("oidc-test", provider)
					dir := t.TempDir()
					cfg.OpenCenter.GitOps.Repository.LocalDir = dir
					cfg.OpenCenter.Cluster.ClusterFQDN = "cluster.example.test"
					headlamp := &services.HeadlampConfig{BaseConfig: services.BaseConfig{Enabled: true}}
					keycloak := &services.KeycloakConfig{
						BaseConfig: services.BaseConfig{Enabled: true},
						Hostname:   "login.example.test",
					}
					cfg.OpenCenter.Services["headlamp"] = headlamp
					cfg.OpenCenter.Services["keycloak"] = keycloak

					oidc := &cfg.OpenCenter.Cluster.Kubernetes.OIDC
					issuer := "https://login.example.test/realms/opencenter"
					client := "opencenter"
					caFile := "/etc/ssl/certs/ca-certificates.crt"
					usernameClaim := "preferred_username"
					groupsClaim := "groups"
					groupsPrefix := "oidc:"
					enabled := true
					switch mode {
					case "default-hostname":
						keycloak.Hostname = ""
						issuer = "https://auth.cluster.example.test/realms/opencenter"
					case "headlamp-disabled":
						headlamp.Enabled = false
						enabled = false
					case "keycloak-missing":
						delete(cfg.OpenCenter.Services, "keycloak")
						enabled = false
					case "identity-disabled":
						cfg.OpenCenter.Identity.OIDC.Enabled = false
						enabled = false
					case "external-identity":
						cfg.OpenCenter.Identity.OIDC.Source = v2.OIDCSourceExternal
						enabled = false
					case "explicit", "explicit-overrides":
						if mode == "explicit" {
							headlamp.Enabled = false
						}
						issuer = "https://identity.example.test/realms/external"
						client = "external-client"
						usernameClaim = "email"
						groupsClaim = "roles"
						oidc.Enabled = true
						oidc.IssuerURL = issuer
						oidc.ClientID = client
						oidc.UsernameClaim = usernameClaim
						oidc.GroupsClaim = groupsClaim
						if mode == "explicit-overrides" {
							issuer = "https://kubernetes.example.test/realms/external"
							client = "kubernetes-client"
							caFile = "/etc/kubernetes/ssl/oidc-ca.pem"
							groupsPrefix = "team:"
							oidc.KubeOIDCURL = issuer
							oidc.KubeOIDCClientID = client
							oidc.KubeOIDCCAFile = caFile
							oidc.KubeOIDCGroupsPrefix = groupsPrefix
						}
					}

					require.NoError(t, RenderInfrastructureCluster(cfg))
					rendered := mustReadFile(t, filepath.Join(dir, "infrastructure", "clusters", cfg.ClusterName(), "main.tf"))
					if !enabled {
						require.NotRegexp(t, `kube_oidc_auth_enabled\s*= true`, rendered)
						require.NotContains(t, rendered, "local.kube_oidc_url")
						return
					}

					require.Regexp(t, `kube_oidc_auth_enabled\s*= true`, rendered)
					for key, value := range map[string]string{
						"url": issuer, "client_id": client, "ca_file": caFile,
						"username_claim": usernameClaim, "username_prefix": "oidc:",
						"groups_claim": groupsClaim, "groups_prefix": groupsPrefix,
					} {
						require.Regexp(t, `kube_oidc_`+key+`\s*= "`+regexp.QuoteMeta(value)+`"`, rendered)
						require.Contains(t, rendered, "local.kube_oidc_"+key)
					}
					require.Contains(t, rendered, "local.kube_oidc_auth_enabled")
				})
			}
		})
	}
}
