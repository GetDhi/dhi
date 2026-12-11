package assets

import "testing"

func TestFolderTargetPreservesNamesAndRejectsTraversal(t *testing.T) {
	for _, tt := range []struct {
		parent, name, want string
		valid              bool
	}{
		{"", " Recipes ", "Recipes", true},
		{"Recipes", "Été 2026", "Recipes/Été 2026", true},
		{"a_b%", "nested", "a_b%/nested", true},
		{"", "..", "", false}, {"", "a/b", "", false}, {"", `a\b`, "", false},
		{"../outside", "folder", "", false}, {"a//b", "folder", "", false}, {"/a", "folder", "", false},
		{"", "bad\x00name", "", false},
	} {
		t.Run(tt.parent+":"+tt.name, func(t *testing.T) {
			got, err := folderTarget(tt.parent, tt.name)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, err)
			}
			if tt.valid && got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
func TestValidateAssetFolderPath(t *testing.T) {
	for _, path := range []string{"", "Recipes/Été 2026", "Folder with spaces"} {
		if got, err := validateAssetFolderPath(path); err != nil || got != path {
			t.Fatalf("%q: %q %v", path, got, err)
		}
	}
	for _, path := range []string{"a/../b", "/a", "a//b", `a\b`} {
		if _, err := validateAssetFolderPath(path); err == nil {
			t.Fatalf("accepted invalid path %q", path)
		}
	}
}
