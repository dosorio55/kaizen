package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDatabasePath(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	cases := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr bool
	}{
		{
			name: "KAIZEN_DB override absolute",
			env: map[string]string{
				"KAIZEN_DB":     "/tmp/kaizen.db",
				"XDG_DATA_HOME": "",
				"HOME":          "",
			},
			want: "/tmp/kaizen.db",
		},
		{
			name: "KAIZEN_DB override relative becomes absolute",
			env: map[string]string{
				"KAIZEN_DB":     "kaizen.db",
				"XDG_DATA_HOME": "",
				"HOME":          "",
			},
			want: filepath.Join(cwd, "kaizen.db"),
		},
		{
			name: "whitespace KAIZEN_DB ignored",
			env: map[string]string{
				"KAIZEN_DB":     "   ",
				"XDG_DATA_HOME": "/xdg",
				"HOME":          "",
			},
			want: "/xdg/kaizen/kaizen.db",
		},
		{
			name: "XDG_DATA_HOME",
			env: map[string]string{
				"KAIZEN_DB":     "",
				"XDG_DATA_HOME": "/xdg",
				"HOME":          "",
			},
			want: "/xdg/kaizen/kaizen.db",
		},
		{
			name: "default home",
			env: map[string]string{
				"KAIZEN_DB":     "",
				"XDG_DATA_HOME": "",
				"HOME":          "/home/test",
			},
			want: "/home/test/.local/share/kaizen/kaizen.db",
		},
		{
			name: "missing home errors",
			env: map[string]string{
				"KAIZEN_DB":     "",
				"XDG_DATA_HOME": "",
				"HOME":          "",
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			got, err := DatabasePath()
			if (err != nil) != tc.wantErr {
				t.Fatalf("DatabasePath() error = %v, wantErr %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if got != tc.want {
				t.Errorf("DatabasePath() = %q, want %q", got, tc.want)
			}
		})
	}
}
