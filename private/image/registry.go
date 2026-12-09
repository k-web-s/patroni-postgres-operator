/*
Copyright 2025 Richard Kojedzinszky

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

  1. Redistributions of source code must retain the above copyright notice, this
     list of conditions and the following disclaimer.

  2. Redistributions in binary form must reproduce the above copyright notice,
     this list of conditions and the following disclaimer in the documentation
     and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS “AS IS”
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/

package image

import "github.com/k-web-s/patroni-postgres-operator/api/v1alpha1"

type registryKey struct {
	version int
	os      v1alpha1.DebianOS
}

var (
	registry = map[registryKey]Image{}
	// Later entries take precedence for the same version/os pair.
	images = []*image{
		{
			// Last tag supporting PostgreSQL 13. This build predates
			// codename-suffixed tags, hence the unqualified tag.
			tag:      "20251017",
			os:       v1alpha1.DebianOSBookworm,
			versions: []int{13, 15},
		},
		{
			tag:        "20261209",
			os:         v1alpha1.DebianOSBookworm,
			osSuffixed: true,
			versions:   []int{15, 17},
		},
		{
			tag:        "20261209",
			os:         v1alpha1.DebianOSTrixie,
			osSuffixed: true,
			versions:   []int{15, 17},
		},
	}
)

func init() {
	for _, img := range images {
		for _, v := range img.versions {
			registry[registryKey{version: v, os: img.os}] = img
		}
	}
}

// GetImage returns the image for the given PostgreSQL version and Debian OS.
// An empty OS defaults to bookworm for compatibility with existing instances.
func GetImage(version int, os v1alpha1.DebianOS) Image {
	if os == "" {
		os = v1alpha1.DebianOSBookworm
	}

	return registry[registryKey{version: version, os: os}]
}
