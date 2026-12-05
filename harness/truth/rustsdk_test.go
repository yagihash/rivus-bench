package truth

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fakeSDKs(t *testing.T, names ...string) string {
	d := t.TempDir()
	sdks := filepath.Join(d, "SDKs")
	for _, n := range names {
		if err := os.MkdirAll(filepath.Join(sdks, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func TestSDKCandidatesOrder(t *testing.T) {
	d := fakeSDKs(t, "MacOSX14.sdk", "MacOSX27.0.sdk", "MacOSX.sdk", "MacOSX9.sdk", "MacOSX27.sdk", "Other.sdk")
	var got []string
	for _, p := range sdkCandidates(filepath.Join(d, "SDKs")) {
		got = append(got, filepath.Base(p))
	}
	want := []string{"MacOSX.sdk", "MacOSX27.sdk", "MacOSX27.0.sdk", "MacOSX14.sdk", "MacOSX9.sdk"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPickSDKFirstThatLinks(t *testing.T) {
	d := fakeSDKs(t, "MacOSX.sdk", "MacOSX27.0.sdk", "MacOSX15.sdk")
	var tried []string
	sdk, err := pickSDK(filepath.Join(d, "SDKs"), func(s string) error {
		tried = append(tried, filepath.Base(s))
		if filepath.Base(s) == "MacOSX15.sdk" {
			return nil
		}
		return errors.New("unknown architecture arm64e.x1-macos\nmore")
	})
	if err != nil || filepath.Base(sdk) != "MacOSX15.sdk" {
		t.Fatalf("got %q, %v", sdk, err)
	}
	if want := []string{"MacOSX.sdk", "MacOSX27.0.sdk", "MacOSX15.sdk"}; !reflect.DeepEqual(tried, want) {
		t.Fatalf("tried %v, want %v", tried, want)
	}
}

func TestChooseLinkEnv(t *testing.T) {
	d := fakeSDKs(t, "MacOSX.sdk", "MacOSX27.0.sdk")
	none := func(string) string { return "" }
	ok := func([]string) error { return nil }
	fail := func([]string) error { return errors.New("ld: unknown architecture") }

	if env, err := chooseLinkEnv("linux", none, d, fail); env != nil || err != nil {
		t.Fatalf("linux: %v, %v", env, err)
	}
	if env, err := chooseLinkEnv("darwin", func(k string) string {
		if k == "SDKROOT" {
			return "/x"
		}
		return ""
	}, d, fail); env != nil || err != nil {
		t.Fatalf("caller's SDKROOT: %v, %v", env, err)
	}
	if env, err := chooseLinkEnv("darwin", none, filepath.Join(d, "missing"), fail); env != nil || err != nil {
		t.Fatalf("no CLT: %v, %v", env, err)
	}
	env, err := chooseLinkEnv("darwin", none, d, ok)
	want := []string{"DEVELOPER_DIR=" + d, "SDKROOT=" + filepath.Join(d, "SDKs", "MacOSX.sdk")}
	if err != nil || !reflect.DeepEqual(env, want) {
		t.Fatalf("got %v, %v; want %v", env, err, want)
	}
	if _, err := chooseLinkEnv("darwin", none, d, fail); err == nil || !strings.Contains(err.Error(), "/var/select/developer_dir") || !strings.Contains(err.Error(), "arm64e.x1-macos") {
		t.Fatalf("want an error naming both causes, got %v", err)
	}
}
