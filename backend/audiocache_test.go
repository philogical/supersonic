package backend

import (
	"path/filepath"
	"testing"
)

func TestAudioCachePathForID(t *testing.T) {
	a := &AudioCache{baseCacheDir: filepath.Join("cache", "audio")}
	tests := []struct {
		id   string
		want string
	}{
		{"3f2a9c1b7d", "3f2a9c1b7d"},
		{"tr-42", "tr-42"},
		{"../../autostart/evil.desktop", ".._.._autostart_evil.desktop"},
		{`..\..\Startup\evil.bat`, ".._.._Startup_evil.bat"},
		{"/etc/passwd", "_etc_passwd"},
		{`C:\evil.bat`, "C__evil.bat"},
		{"..", "_"},
		{".", "_"},
		{"", "_"},
	}
	for _, tt := range tests {
		want := filepath.Join(a.baseCacheDir, tt.want)
		if got := a.pathForID(tt.id); got != want {
			t.Errorf("pathForID(%q) = %q, want %q", tt.id, got, want)
		}
	}
}
