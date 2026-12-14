package main

import "testing"

func TestFileExtension(t *testing.T) {
	cases := map[string]string{
		"photo.jpg":   "jpg",
		"photo.heic":  "heic",
		"archive.tar": "tar",
		"noext":       "",
	}
	for name, want := range cases {
		if got := fileExtension(name); got != want {
			t.Errorf("fileExtension(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestReplaceExtension(t *testing.T) {
	cases := map[string]struct {
		name string
		ext  string
	}{
		"photo.heic": {"photo.jpg", "jpg"},
		"photo.png":  {"photo.png", "png"},
		"a.b.c":      {"a.b.jpg", "jpg"},
	}
	for name, want := range cases {
		if got := replaceExtension(name, want.ext); got != want.name {
			t.Errorf("replaceExtension(%q, %q) = %q, want %q", name, want.ext, got, want.name)
		}
	}
}
