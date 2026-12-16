package server

import (
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestParseTargetURLFollowedByPunctuation(t *testing.T) {
	cases := []struct {
		text   string
		scheme string
		host   string
		port   int
	}{
		{"Assess http://juiceshop:3000, then report.", "http", "juiceshop", 3000},
		{"Assess http://juiceshop:3000.", "http", "juiceshop", 3000},
		{"Scope: http://juiceshop:3000; nothing else", "http", "juiceshop", 3000},
		{"The lab (http://juiceshop:3000) is ours", "http", "juiceshop", 3000},
		{"Test https://app.example.com:8080, only the API", "https", "app.example.com", 8080},
		{"Target is https://example.com.", "https", "example.com", 443},
		{"Start at https://example.com/login?next=/a, then pivot", "https", "example.com", 443},
		{"http://juiceshop:3000", "http", "juiceshop", 3000},
		{"Assess http://juiceshop.", "http", "juiceshop", 80},
		{"Assess http://10.0.0.5.", "http", "10.0.0.5", 80},
		{"Assess http://juiceshop:3000。", "http", "juiceshop", 3000},
		{"Assess “http://juiceshop:3000”", "http", "juiceshop", 3000},
		{"See https://en.wikipedia.org/wiki/Foo_(bar).", "https", "en.wikipedia.org", 443},
		{"(https://en.wikipedia.org/wiki/Foo_(bar))", "https", "en.wikipedia.org", 443},
		{"http://[::1]", "http", "::1", 80},
		{"http://[::1]:8080", "http", "::1", 8080},
		{"Assess http://[fd00::10].", "http", "fd00::10", 80},
		{"[http://[::1]:8080]", "http", "::1", 8080},
	}
	for _, c := range cases {
		scheme, host, port, ok := parseTarget(c.text)
		if !ok || scheme != c.scheme || host != c.host || port != c.port {
			t.Errorf("parseTarget(%q) = %q, %q, %d, %v; want %q, %q, %d, true",
				c.text, scheme, host, port, ok, c.scheme, c.host, c.port)
		}
	}
}

func TestParseTargetSkipsAndroidPackagesAndKeepsWebDomains(t *testing.T) {
	nonWebCases := []string{
		"Assess Android APK oversecured.ovaa for security vulnerabilities",
		"Audit b3nac.injuredandroid on emulator-5554",
		"Pentest jakhar.aseem.diva Android application",
		"Analyze com.insecureshop APK in /workspace/insecureshop.apk",
		"Analyze /workspace/ovaa.apk for hardcoded secrets",
		"Inspect package com.example.shop for exported activities",
		"Test Android app com.example.app deep links",
		"Check android:com.example.bank and content://com.example.bank.provider/users",
		"Launch oversecured.ovaa/.activities.WebViewActivity",
		"Inspect intent oversecured://ovaa.app/open",
	}
	for _, text := range nonWebCases {
		if scheme, host, port, ok := parseTarget(text); ok {
			t.Errorf("parseTarget(%q) = (%q, %q, %d, true); want ok=false", text, scheme, host, port)
		}
	}

	webCases := []struct {
		text   string
		scheme string
		host   string
		port   int
	}{
		{"Assess example.com for vulnerabilities", "https", "example.com", 443},
		{"Audit api.target.io endpoints", "https", "api.target.io", 443},
		{"Assess demo.github.io static site", "https", "demo.github.io", 443},
		{"Test http://app.local:8080/login", "http", "app.local", 8080},
		{"Test http://ctf.local/flag", "http", "ctf.local", 80},
		{"Test ctf.local challenges", "https", "ctf.local", 443},
		{"Test app.local:8080 directly", "http", "app.local", 8080},
		{"Assess Android app oversecured.ovaa against backend api.target.io", "https", "api.target.io", 443},
		{"Assess com.insecureshop with API https://shop.example.com/api", "https", "shop.example.com", 443},
	}
	for _, c := range webCases {
		scheme, host, port, ok := parseTarget(c.text)
		if !ok || scheme != c.scheme || host != c.host || port != c.port {
			t.Errorf("parseTarget(%q) = (%q, %q, %d, %v); want (%q, %q, %d, true)",
				c.text, scheme, host, port, ok, c.scheme, c.host, c.port)
		}
	}
}

func TestParseTargetForTaskRespectsAppScopeAndAndroidProfile(t *testing.T) {
	// Even when a package ID ends in a real ICANN gTLD (.shop, .app, .bank),
	// matching an app scope or running under android_apk must never seed it as
	// a web service/domain asset.
	appScopes := map[string]bool{
		"com.example.shop": true,
		"acme.mobile.app":  true,
	}
	for _, text := range []string{
		"Assess com.example.shop",
		"Assess acme.mobile.app",
		"Test oversecured.ovaa and com.insecureshop",
	} {
		if scheme, host, port, ok := parseTargetForTask(text, appScopes, false); ok {
			t.Errorf("parseTargetForTask(%q, appScopes, false) = (%q, %q, %d, true); want ok=false", text, scheme, host, port)
		}
	}

	// Under android_apk profile (before app scopes may even be inserted), bare
	// reverse-DNS packages like com.example.shop are skipped, while explicit
	// backend URLs or real web domains are still parsed.
	if scheme, host, port, ok := parseTargetForTask("Assess com.example.shop", nil, true); ok {
		t.Errorf("parseTargetForTask android_apk(%q) = (%q, %q, %d, true); want ok=false", "Assess com.example.shop", scheme, host, port)
	}
	if scheme, host, port, ok := parseTargetForTask("Assess com.example.shop backend https://api.example.com", appScopes, true); !ok || scheme != "https" || host != "api.example.com" || port != 443 {
		t.Errorf("parseTargetForTask explicit backend = (%q, %q, %d, %v); want (https, api.example.com, 443, true)", scheme, host, port, ok)
	}
	if scheme, host, port, ok := parseTargetForTask("Assess com.example.shop backend api.target.io", appScopes, true); !ok || scheme != "https" || host != "api.target.io" || port != 443 {
		t.Errorf("parseTargetForTask bare backend = (%q, %q, %d, %v); want (https, api.target.io, 443, true)", scheme, host, port, ok)
	}
}

func TestSeedTargetFromRulesPrefersTheOperatorsExactTarget(t *testing.T) {
	rule := func(id int64, kind, pattern string) db.AssetInterceptRule {
		return db.AssetInterceptRule{ID: id, Enabled: true, Action: "allow", Kind: kind, Pattern: pattern}
	}
	disabled := rule(1, "exact_domain", "disabled.lab")
	disabled.Enabled = false
	blocked := rule(2, "exact_domain", "blocked.lab")
	blocked.Action = "block"
	rules := []db.AssetInterceptRule{rule(5, "exact_domain", "www.shop.lab"), disabled, blocked, rule(3, "domain_suffix", "shop.lab"), rule(4, "exact_domain", "shop.lab")}
	for _, c := range []struct {
		name, text, want string
		rules            []db.AssetInterceptRule
	}{
		{"reference URL in the goal", "Pentest *.shop.lab, resolve names at https://dns.google/resolve", "https://shop.lab", rules},
		{"text already names an allowed host with a port", "Test http://www.shop.lab:3000/login", "", rules},
		{"no target in the text", "Full assessment", "https://shop.lab", rules},
		{"exact ip", "see https://crt.sh", "10.0.0.7", []db.AssetInterceptRule{rule(1, "exact_ip", "10.0.0.7")}},
		{"exact url", "see https://crt.sh", "http://app.lab:8080/login", []db.AssetInterceptRule{rule(1, "exact_url", "http://app.lab:8080/login")}},
		{"a range names no single target", "see https://crt.sh", "", []db.AssetInterceptRule{rule(1, "cidr", "10.0.0.0/24")}},
	} {
		if got := seedTargetFromRules(c.rules, c.text); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// A path or a tool name before the URL must not become the target.
func TestParseTargetKeepsTheURLOverEarlierText(t *testing.T) {
	for _, text := range []string{"Test SQLi on /login.php at http://juiceshop:3000", "ASP.NET app at http://juiceshop:3000"} {
		if scheme, host, port, ok := parseTarget(text); !ok || scheme != "http" || host != "juiceshop" || port != 3000 {
			t.Errorf("parseTarget(%q) = %q, %q, %d, %v", text, scheme, host, port, ok)
		}
	}
}
