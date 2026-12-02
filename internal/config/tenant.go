package config

type TenantConfig struct {
	BaseDomain   string
	DefaultSlug  string
}

func loadTenantConfig() TenantConfig {
	return TenantConfig{
		BaseDomain:  getEnv("TENANT_BASE_DOMAIN", "localhost"),
		DefaultSlug: getEnv("DEFAULT_INSTITUTION_SLUG", "campuscore-demo-university"),
	}
}
