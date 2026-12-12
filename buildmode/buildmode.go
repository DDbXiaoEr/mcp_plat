// Copyright (C) 2026 Zhaoquan Wang
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// Package buildmode 提供编译时注入的构建模式（debug/release）。
//
// 由 Makefile 通过 -ldflags "-X mcp_plat-console/buildmode.Mode=debug|release" 注入，
// 用于统一控制 gin 运行模式与 GORM 日志级别：
//
//	debug   —— gin=debug（调试横幅、路由清单），GORM=logger.Info（打印全部 SQL，默认值）
//	release —— gin=release，GORM=logger.Silent（不打印 SQL）
//
// 本包不依赖项目内其他包，供 database / auditstore / main 等底层安全引用。
package buildmode

// Author: deepseek-v4-pro / opencode

import (
	"strings"

	"gorm.io/gorm/logger"
)

// Mode 构建模式：debug（默认）| release。
// 由 Makefile 编译时通过 ldflags 注入，运行时只读。
// 注：gin v1.12 起不再有可被 ldflags 覆写的 gin.mode 字符串变量，
// 需在入口用 GinMode() 显式调用 gin.SetMode。
var Mode = "debug"

// IsRelease 报告当前是否为 release 构建。
func IsRelease() bool {
	switch normalize(Mode) {
	case "release", "prod", "production":
		return true
	default:
		return false
	}
}

// GinMode 返回 gin.SetMode 所需的模式字符串（"debug" | "release"）。
func GinMode() string {
	if IsRelease() {
		return "release"
	}
	return "debug"
}

// GormLogLevel 把构建模式映射为 GORM 日志级别：
// debug → logger.Info（打印全部 SQL），release → logger.Silent（静默）。
func GormLogLevel() logger.LogLevel {
	if IsRelease() {
		return logger.Silent
	}
	return logger.Info
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
