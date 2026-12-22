//go:build test

package app

import (
	"context"
	"errors"
	"testing"

	"jcourse/internal/domain/setting"
)

func TestSystemSettingsDefaultEmailDomains(t *testing.T) {
	svc := newSystemSettingsService(setting.NewMockSystemRepository(), nil)
	items, err := svc.List(context.Background(), true)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	want := "@sjtu.edu.cn,@alumni.sjtu.edu.cn"
	values := make(map[string]string, len(items))
	for _, item := range items {
		values[item.Definition.Key] = item.Value
	}
	if got := values[setting.SystemSettingKeyAuthEmailDomain]; got != want {
		t.Fatalf("email domains = %q, want %q", got, want)
	}
	if got := values[setting.SystemSettingKeyAuthRegistrationEmailWhitelist]; got != want {
		t.Fatalf("registration email whitelist = %q, want %q", got, want)
	}
}

func TestSystemSettingsEmailValidators(t *testing.T) {
	svc := newSystemSettingsService(setting.NewMockSystemRepository(), nil)
	ctx := context.Background()

	if _, err := svc.Save(ctx, setting.SystemSettingKeyAuthEmailDomain, "@sjtu.edu.cn, @alumni.sjtu.edu.cn"); err != nil {
		t.Fatalf("Save email domains: %v", err)
	}
	for _, value := range []string{"", "sjtu.edu.cn", "@", "@sjtu.edu.cn,@", "@sjtu.edu.cn@example.com"} {
		if _, err := svc.Save(ctx, setting.SystemSettingKeyAuthEmailDomain, value); !errors.Is(err, setting.ErrInvalidSystemSettingValue) {
			t.Fatalf("Save email domains %q error = %v, want ErrInvalidSystemSettingValue", value, err)
		}
	}

	if _, err := svc.Save(ctx, setting.SystemSettingKeyAuthRegistrationEmailWhitelist, "@sjtu.edu.cn, alice@alumni.sjtu.edu.cn, *"); err != nil {
		t.Fatalf("Save email whitelist: %v", err)
	}
	for _, value := range []string{"", "alice", "alice@", "@"} {
		if _, err := svc.Save(ctx, setting.SystemSettingKeyAuthRegistrationEmailWhitelist, value); !errors.Is(err, setting.ErrInvalidSystemSettingValue) {
			t.Fatalf("Save email whitelist %q error = %v, want ErrInvalidSystemSettingValue", value, err)
		}
	}
}
