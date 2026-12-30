package plugin_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPackageIsReproducible(t *testing.T) {
	manifest, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var info struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifest, &info); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join("dist", fmt.Sprintf("%s-%s-any.zip", info.Name, info.Version))
	build := func(tz string) []byte {
		cmd := exec.Command("make", "package")
		env := make([]string, 0, len(os.Environ())+1)
		for _, item := range os.Environ() {
			if !strings.HasPrefix(item, "TZ=") {
				env = append(env, item)
			}
		}
		cmd.Env = append(env, "TZ="+tz)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("make package (TZ=%s): %v\n%s", tz, err, out)
		}
		body, err := os.ReadFile(archive)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}

	utc := build("UTC")
	other := build("Asia/Shanghai")
	if !bytes.Equal(utc, other) {
		t.Fatalf("package differs between time zones: UTC sha256 %x, Asia/Shanghai sha256 %x",
			sha256.Sum256(utc), sha256.Sum256(other))
	}

	reader, err := zip.NewReader(bytes.NewReader(utc), int64(len(utc)))
	if err != nil {
		t.Fatal(err)
	}
	fixed := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	var names []string
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || strings.HasSuffix(file.Name, "/") {
			t.Errorf("archive contains directory entry %q", file.Name)
		}
		if !file.Modified.UTC().Equal(fixed) {
			t.Errorf("%s: modified time is %s, want %s", file.Name, file.Modified.UTC(), fixed)
		}
		if mode := file.Mode().Perm(); mode != 0o644 {
			t.Errorf("%s: mode is %04o, want 0644", file.Name, mode)
		}
		if len(file.Extra) != 0 {
			t.Errorf("%s: has %d extra field bytes, want none", file.Name, len(file.Extra))
		}
		names = append(names, file.Name)
	}
	if !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Errorf("archive entries are not strictly sorted: %v", names)
	}

	var want []string
	want = append(want, "LICENSE", "mcp.json", "plugin.json")
	for _, root := range []string{"assets", "skills"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() {
				want = append(want, filepath.ToSlash(path))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("archive entries are %v, want %v", names, want)
	}
}
