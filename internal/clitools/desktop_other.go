//go:build !darwin

package clitools

import (
	"context"
	"time"
)

func inspectClaudeDesktop(_ EnvOptions, spec toolSpec) ToolStatus {
	return ToolStatus{
		ID:            spec.ID,
		Name:          spec.Name,
		Command:       spec.Command,
		PackageName:   spec.PackageName,
		InstallMethod: MethodNone,
		Note:          "当前系统暂不支持自动升级 Claude Desktop",
	}
}

func checkLatestClaudeDesktop(_ context.Context, _ EnvOptions) (string, string, string, string) {
	return "", "", "", "当前系统暂不支持检查 Claude Desktop 更新"
}

func upgradeClaudeDesktop(
	_ context.Context,
	_ EnvOptions,
	_ func(string),
	_ func(EnvOptions) (any, error),
) (UpgradeResult, any) {
	start := time.Now()
	return UpgradeResult{
		ID:         ToolClaudeDesktop,
		Name:       toolSpecs[ToolClaudeDesktop].Name,
		OK:         false,
		Message:    "当前系统暂不支持自动升级 Claude Desktop",
		DurationMs: time.Since(start).Milliseconds(),
	}, nil
}
