/*
Copyright 2026 Richard Kojedzinszky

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

import (
	"slices"
	"testing"

	"github.com/k-web-s/patroni-postgres-operator/api/v1alpha1"
)

func TestGetImage(t *testing.T) {
	tests := []struct {
		name    string
		version int
		os      v1alpha1.DebianOS
		want    string
	}{
		{
			name:    "bookworm 13",
			version: 13,
			os:      v1alpha1.DebianOSBookworm,
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20251017",
		},
		{
			name:    "empty os defaults to bookworm",
			version: 13,
			os:      "",
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20251017",
		},
		{
			name:    "bookworm 15",
			version: 15,
			os:      v1alpha1.DebianOSBookworm,
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20261209-bookworm",
		},
		{
			name:    "bookworm 17",
			version: 17,
			os:      v1alpha1.DebianOSBookworm,
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20261209-bookworm",
		},
		{
			name:    "trixie 15",
			version: 15,
			os:      v1alpha1.DebianOSTrixie,
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20261209-trixie",
		},
		{
			name:    "trixie 17",
			version: 17,
			os:      v1alpha1.DebianOSTrixie,
			want:    "ghcr.io/rkojedzinszky/postgres-patroni:20261209-trixie",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := GetImage(tt.version, tt.os)
			if img == nil {
				t.Fatalf("GetImage(%d, %q) returned nil", tt.version, tt.os)
			}

			if got := img.Image(); got != tt.want {
				t.Errorf("GetImage(%d, %q).Image() = %q, want %q", tt.version, tt.os, got, tt.want)
			}
		})
	}
}

func TestGetImageUnsupported(t *testing.T) {
	tests := []struct {
		name    string
		version int
		os      v1alpha1.DebianOS
	}{
		{
			name:    "trixie 13",
			version: 13,
			os:      v1alpha1.DebianOSTrixie,
		},
		{
			name:    "bookworm 14",
			version: 14,
			os:      v1alpha1.DebianOSBookworm,
		},
		{
			name:    "trixie 18",
			version: 18,
			os:      v1alpha1.DebianOSTrixie,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if img := GetImage(tt.version, tt.os); img != nil {
				t.Errorf("GetImage(%d, %q) = %q, want nil", tt.version, tt.os, img.Image())
			}
		})
	}
}

func TestUpgradeVersions(t *testing.T) {
	tests := []struct {
		name    string
		version int
		os      v1alpha1.DebianOS
		want    []int
	}{
		{
			name:    "bookworm 13",
			version: 13,
			os:      v1alpha1.DebianOSBookworm,
			want:    []int{15},
		},
		{
			name:    "bookworm 15",
			version: 15,
			os:      v1alpha1.DebianOSBookworm,
			want:    []int{17},
		},
		{
			name:    "trixie 15",
			version: 15,
			os:      v1alpha1.DebianOSTrixie,
			want:    []int{17},
		},
		{
			name:    "bookworm 17",
			version: 17,
			os:      v1alpha1.DebianOSBookworm,
			want:    []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := GetImage(tt.version, tt.os)
			if img == nil {
				t.Fatalf("GetImage(%d, %q) returned nil", tt.version, tt.os)
			}

			if got := img.UpgradeVersions(tt.version); !slices.Equal(got, tt.want) {
				t.Errorf("UpgradeVersions(%d) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}
