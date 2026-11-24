package config

import "testing"

func TestLoadGuards(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{"lokal mit Dev-Login", map[string]string{"DEV_LOGIN": "true"}, false},
		{"Prod mit Schul-Tenant", map[string]string{
			"MICROSOFT_CLIENT_ID": "x", "MICROSOFT_TENANT_ID": "tenant-guid", "ALLOWED_EMAIL_DOMAINS": "schule.de",
		}, false},
		{"Dev-Login + Microsoft", map[string]string{"MICROSOFT_CLIENT_ID": "x", "DEV_LOGIN": "true"}, true},
		{"Domain-Sperre ohne Tenant-Liste", map[string]string{
			"MICROSOFT_CLIENT_ID": "x", "MICROSOFT_TENANT_ID": "organizations", "ALLOWED_EMAIL_DOMAINS": "schule.de",
		}, true},
		{"Domain-Sperre mit Tenant-Liste", map[string]string{
			"MICROSOFT_CLIENT_ID": "x", "MICROSOFT_TENANT_ID": "organizations", "ALLOWED_EMAIL_DOMAINS": "schule.de",
			"MICROSOFT_ALLOWED_TENANT_IDS": "tenant-guid",
		}, false},
		{"Cloudflare-Header", map[string]string{"DEV_LOGIN": "true", "CLIENT_IP_HEADER": "CF-Connecting-IP"}, false},
		{"fälschbarer Header", map[string]string{"DEV_LOGIN": "true", "CLIENT_IP_HEADER": "X-Forwarded-For"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, k := range []string{"MICROSOFT_CLIENT_ID", "MICROSOFT_TENANT_ID", "ALLOWED_EMAIL_DOMAINS",
				"MICROSOFT_ALLOWED_TENANT_IDS", "DEV_LOGIN", "CLIENT_IP_HEADER"} {
				t.Setenv(k, "")
			}
			t.Setenv("DATABASE_URL", "postgres://test")
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			_, err := Load()
			if (err != nil) != c.wantErr {
				t.Errorf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}
