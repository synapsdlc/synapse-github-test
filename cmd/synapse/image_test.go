package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A tag of an image is a moving name. The published jobs that name an
// image name it by its digest, so that the program that judges runs
// on what the job file says.
func TestTheCIJobsNameTheImageByItsDigest(t *testing.T) {
	image := regexp.MustCompile(`(?m)^\s*image:\s*(\S+)\s*$`)
	byDigest := regexp.MustCompile(`^docker\.io/library/golang:[0-9]+\.[0-9]+\.[0-9]+@sha256:[0-9a-f]{64}$`)
	for _, name := range []string{"forgejo.yml", "gitlab.yml"} {
		job, err := os.ReadFile(filepath.Join("..", "..", "ci", name)) //nolint:gosec // G304: a file of this repository.
		if err != nil {
			t.Error(err)
			continue
		}
		images := image.FindAllStringSubmatch(string(job), -1)
		if len(images) == 0 {
			t.Errorf("ci/%s names no image", name)
		}
		for _, found := range images {
			if !byDigest.MatchString(found[1]) {
				t.Errorf("ci/%s names the image %s: expected a full version of Go and its digest", name, found[1])
			}
		}
		if strings.Contains(string(job), "name the image by its digest before") {
			t.Errorf("ci/%s still asks the reader to name the digest", name)
		}
	}
}
