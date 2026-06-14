package file

import "testing"

func TestSanitizeFileName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"normal.txt", "normal.txt"},
		{"../../etc/passwd", "passwd"},
		{" file with spaces ", "file_with_spaces"},
		{"file*name?bad", "file_name_bad"},
		{"<script>alert(1)</script>", "script_"},
		{"", "file"},
		{".", "file"},
		{"...", "file"},
		{"valid-file_2.0.txt", "valid-file_2.0.txt"},
		{"/", "file"},
		{"   ", "file"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := SanitizeFileName(tt.input)
			if got != tt.want {
				t.Errorf("SanitizeFileName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetFileExtension(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"file.txt", ".txt"},
		{"archive.tar.gz", ".gz"},
		{"noextension", ""},
		{".gitignore", ".gitignore"},
		{"file.TXT", ".txt"},
		{"file.t!xt", ".txt"},
		{"file.12345678901234567890", ".1234567890"},
		{"../../test.jpg", ".jpg"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := GetFileExtension(tt.input)
			if got != tt.want {
				t.Errorf("GetFileExtension(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
