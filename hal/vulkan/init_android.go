//go:build android && arm64

// Copyright 2026 The GoGPU Authors
// SPDX-License-Identifier: MIT

package vulkan

import "github.com/dvoyni/wgpu/hal"

func init() {
	hal.RegisterBackend(Backend{})
}
