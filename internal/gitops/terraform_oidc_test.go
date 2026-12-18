package gitops

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opencenter-cloud/opencenter-cli/internal/config/services"
	"github.com/stretchr/testify/require"
)

func TestTerraformOIDCForHeadlampAndKeycloak(t *testing.T) {
	for _, provider := range []string{"openstack", "baremetal", "vmware"} {
		for _, mode := range []string{"bundled", "disabled", "explicit"} {
			t.Run(provider+"/"+mode, func(t *testing.T) {
				cfg := mustNewGitOpsTestConfig("oidc-test", provider)
				dir := t.TempDir()
				cfg.OpenCenter.GitOps.Repository.LocalDir = dir
				cfg.OpenCenter.Services["headlamp"] = services.HeadlampConfig{
					BaseConfig: services.BaseConfig{Enabled: mode == "bundled"},
				}
				cfg.OpenCenter.Services["keycloak"] = services.KeycloakConfig{
					BaseConfig: services.BaseConfig{Enabled: true},
					Hostname:   "auth.oc.example.com",
				}

				issuer := "https://auth.oc.example.com/realms/opencenter"
				client := "opencenter"
				if mode == "explicit" {
					issuer = "https://identity.example.com/realms/external"
					client = "external-client"
					cfg.OpenCenter.Cluster.Kubernetes.OIDC.Enabled = true
					cfg.OpenCenter.Cluster.Kubernetes.OIDC.IssuerURL = issuer
					cfg.OpenCenter.Cluster.Kubernetes.OIDC.ClientID = client
					cfg.OpenCenter.Cluster.Kubernetes.OIDC.KubeOIDCCAFile = "/etc/oidc/ca.pem"
				}

				require.NoError(t, RenderInfrastructureCluster(cfg))
				data, err := os.ReadFile(filepath.Join(dir, "infrastructure", "clusters", cfg.ClusterName(), "main.tf"))
				require.NoError(t, err)
				rendered := string(data)
				if mode == "disabled" {
					require.NotRegexp(t, `kube_oidc_auth_enabled\s*= true`, rendered)
					require.NotContains(t, rendered, "local.kube_oidc_url")
					return
				}
				require.Regexp(t, `kube_oidc_auth_enabled\s*= true`, rendered)
				require.Regexp(t, `kube_oidc_url\s*= "https://`, rendered)
				require.Contains(t, rendered, `"`+issuer+`"`)
				require.Contains(t, rendered, `"`+client+`"`)
				require.Contains(t, rendered, "local.kube_oidc_url")
				require.Regexp(t, `kube_oidc_groups_prefix\s*= "oidc:"`, rendered)
				if mode == "explicit" {
					require.Contains(t, rendered, `"/etc/oidc/ca.pem"`)
				} else {
					require.Regexp(t, `kube_oidc_ca_file\s*= ""`, rendered)
					require.Regexp(t, `kube_oidc_username_claim\s*= "preferred_username"`, rendered)
				}
			})
		}
	}
}
