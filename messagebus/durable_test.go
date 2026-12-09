package messagebus

import "testing"

func TestDurableName(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		subject string
		want    string
	}{
		{
			name:    "empty source preserves legacy format",
			source:  "",
			subject: "auth.otp.requested",
			want:    "orbit-auth_otp_requested",
		},
		{
			name:    "whitespace source treated as empty",
			source:  "   ",
			subject: "auth.otp.requested",
			want:    "orbit-auth_otp_requested",
		},
		{
			name:    "with source prefixes durable",
			source:  "orbit-auth",
			subject: "auth.otp.requested",
			want:    "orbit-orbit-auth_auth_otp_requested",
		},
		{
			name:    "sanitizes disallowed chars in source and subject",
			source:  "svc.a/b*c>d e",
			subject: "dom.ent.act/1*2>3 4",
			want:    "orbit-svc_a_b_c_d_e_dom_ent_act_1_2_3_4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := durableName(tc.source, tc.subject); got != tc.want {
				t.Fatalf("durableName(%q, %q) = %q, want %q", tc.source, tc.subject, got, tc.want)
			}
		})
	}
}

func TestDurableNameDistinctPerSource(t *testing.T) {
	a := durableName("orbit-auth", "auth.otp.requested")
	b := durableName("orbit-notify", "auth.otp.requested")
	if a == b {
		t.Fatalf("expected distinct durable names for different sources, both got %q", a)
	}
}

func TestStreamMaxBytes(t *testing.T) {
	if got := streamMaxBytes(Config{}); got != 1<<30 {
		t.Fatalf("default streamMaxBytes = %d, want %d", got, 1<<30)
	}
	if got := streamMaxBytes(Config{StreamMaxBytes: -1}); got != 1<<30 {
		t.Fatalf("negative streamMaxBytes = %d, want %d", got, 1<<30)
	}
	const custom int64 = 512 << 20
	if got := streamMaxBytes(Config{StreamMaxBytes: custom}); got != custom {
		t.Fatalf("custom streamMaxBytes = %d, want %d", got, custom)
	}
}
