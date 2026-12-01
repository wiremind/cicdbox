package main

import (
	"strings"
	"testing"
)

func TestListenHelmDebug(t *testing.T) {
	tt := []struct {
		description string
		diff        string
		expect      string
		args        []string
	}{
		{"debug logs", absoluteTestPath("helm_debug_1.in"), absoluteTestPath("helm_debug_1.outt"), []string{}},
		{"no debug logs", absoluteTestPath("helm_debug_2.in"), absoluteTestPath("helm_debug_2.outt"), []string{}},
		{"drop helm manifests", absoluteTestPath("helm_debug_manifest.in"), absoluteTestPath("helm_debug_manifest_drop_manifests.outt"), []string{"--drop-helm-manifests"}},
		{"drop helm manifests helm prefix", absoluteTestPath("helm_debug_manifest_prefix.in"), absoluteTestPath("helm_debug_manifest_drop_manifests.outt"), []string{"--drop-helm-manifests"}},
		{"drop helm prefixed", absoluteTestPath("helm_debug_prefixed.in"), absoluteTestPath("helm_debug_prefixed_drop_prefixed.outt"), []string{"--drop-helm-prefixed"}},
	}
	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			input, expect := loadTestFiles(tc.diff, tc.expect)

			var output strings.Builder
			listenHelmDebug(input, &output, tc.args)
			assertEqual(t, expect, output)
		})
	}
}

func TestListenHelmDebugLongManifestLine(t *testing.T) {
	crd := `{"apiVersion":"apiextensions.k8s.io/v1","kind":"CustomResourceDefinition","spec":{"description":"` + strings.Repeat("x", 2*1024*1024) + `"}}`
	in := "helm:vaGzI> upgrade.go:150: [debug] performing update for release\n---\n" + crd + "\nhelm:vaGzI> client.go:128: [debug] creating 1 resource(s)\n"

	var output strings.Builder
	listenHelmDebug(newLineScanner(strings.NewReader(in)), &output, []string{"--drop-helm-manifests"})

	expect := "\x1b[0;33mcicdbox: Helm debug logs and filtered non-debug output will be displayed...\x1b[0m\n" +
		"performing update for release\ncreating 1 resource(s)\n"
	if output.String() != expect {
		t.Fatalf("unexpected output of %d bytes: %.200q", output.Len(), output.String())
	}
}
