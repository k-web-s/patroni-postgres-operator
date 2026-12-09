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

import (
	"fmt"

	"github.com/k-web-s/patroni-postgres-operator/api/v1alpha1"
)

const repository = "ghcr.io/rkojedzinszky/postgres-patroni"

type Image interface {
	Image() string
	UpgradeVersions(version int) []int
}

type image struct {
	tag        string
	os         v1alpha1.DebianOS
	osSuffixed bool
	versions   []int
}

func (i image) Image() string {
	tag := i.tag
	if i.osSuffixed {
		tag = fmt.Sprintf("%s-%s", tag, i.os)
	}

	return fmt.Sprintf("%s:%s", repository, tag)
}

func (i image) UpgradeVersions(version int) []int {
	ret := make([]int, 0, len(i.versions))
	for _, v := range i.versions {
		if v > version {
			ret = append(ret, v)
		}
	}

	return ret
}
