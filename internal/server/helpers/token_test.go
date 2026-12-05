package helpers

import "testing"

func Test_getBase64String(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		want    string
		wantErr bool
	}{
		{
			name:    "Valid Base64 'Hello'",
			token:   "aGVsbG8=",
			want:    "hello",
			wantErr: false,
		},
		{
			name:    "Valid Base64 UTF8 - 'æøå\n'",
			token:   "w6bDuMOlCg==",
			want:    "æøå\n",
			wantErr: false,
		},
		{
			name:    "Valid Base64 / Invalid UTF8",
			token:   "////",
			wantErr: true,
		},
		{
			name:    "Invalid Base64 characters",
			token:   "abc$123",
			wantErr: true,
		},
		{
			name:    "Invalid padding",
			token:   "aGVsbG8===",
			wantErr: true,
		},
		{
			name:    "Invalid Empty string",
			token:   "",
			wantErr: true,
		},
		{
			name:    "Invalid Base64 with whitespace",
			token:   "aG Vs bG8=",
			wantErr: true,
		},
		{
			name:    "Invalid Base64 corrupted padding",
			token:   "YW55IGNhcm5hbCBwbGVhcw",
			wantErr: true,
		},
		{
			name:    "Invalid Base64 corrupted padding",
			token:   "YW55IGNhcm5hbCBwbGVhcw",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := getBase64String(tt.token)

			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("getBase64String() failed: %v", gotErr)
				}
				return
			}

			if tt.wantErr {
				t.Fatalf("getBase64String() succeeded unexpectedly = %q", got)
			}

			if got != tt.want {
				t.Errorf("getBase64String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveBearerToken(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		want       string
	}{
		{
			name:       "Invalid: Non-B64 AuthHeader Unicode",
			authHeader: "Møl",
			want:       "",
		},
		{
			name:       "Valid: Prefixed B64 AuthHeader Unicode",
			authHeader: "b64:TcO4bA==",
			want:       "Møl",
		},
		{
			name:       "Valid: Prefixed B64 AuthHeader with whitespace",
			authHeader: "b64:Rm9ybXVsYSAx",
			want:       "Formula_1",
		},
		{
			name:       "Invalid: Prefixed B64 AuthHeader not base64",
			authHeader: "b64:endy!",
			want:       "",
		},
		{
			name:       "Invalid: Prefixed B64 AuthHeader not UTF-8",
			authHeader: "b64:////",
			want:       "",
		},
		{
			name:       "Valid: Plain token that is also valid B64 is not decoded",
			authHeader: "endy",
			want:       "endy",
		},
		{
			name:       "Invalid: Unprefixed B64 with padding is not decoded",
			authHeader: "TcO4bA==",
			want:       "",
		},
		{
			name:       "Valid: UUID token",
			authHeader: "3f2b8c1e-9d4a-4e6b-8f7a-1c2d3e4f5a6b",
			want:       "3f2b8c1e-9d4a-4e6b-8f7a-1c2d3e4f5a6b",
		},
		{
			name:       "Valid: Non-B64 AuthHeader ASCII",
			authHeader: "Formula1",
			want:       "Formula1",
		},
		{
			name:       "Valid: Non-B64 AuthHeader ASCII with whitespace",
			authHeader: "Formula 1",
			want:       "Formula_1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveBearerToken("Bearer " + tt.authHeader)
			if got != tt.want {
				t.Errorf("ResolveBearerToken(): (%s) should be (%v)", got, tt.want)
			}
		})
	}
}
