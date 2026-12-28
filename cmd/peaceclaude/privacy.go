package main

import (
	"fmt"
	"strings"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

func cmdPrivacy(args []string) error {
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
		args = args[1:]
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch sub {
	case "status":
		st := profile.DesiredPrivacyState(cfg)
		fmt.Println("Claude Code 隐私开关状态（关闭项将从 settings.json 删除键，绝不写 \"0\"）:")
		fmt.Printf("  DISABLE_TELEMETRY / DO_NOT_TRACK:         %v\n", st.DisableTelemetry)
		fmt.Printf("  DISABLE_ERROR_REPORTING:                  %v\n", st.DisableErrorReporting)
		fmt.Printf("  CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY:      %v\n", st.DisableFeedbackSurvey)
		fmt.Printf("  DISABLE_FEEDBACK_COMMAND:                 %v\n", st.DisableFeedbackCommand)
		fmt.Printf("  DISABLE_BUG_COMMAND:                      %v\n", st.DisableBugCommand)
		fmt.Printf("  DISABLE_AUTOUPDATER:                      %v\n", st.DisableAutoupdater)
		fmt.Printf("  CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: %v\n", st.DisableNonessentialTraffic)
		fmt.Printf("  剥离 IDE/终端/CI/SSH 宿主指纹变量:        %v\n", st.StripHostFingerprints)
		fmt.Printf("  permissions.deny 敏感文件读取黑名单:      %v (%d 条托管规则)\n", st.DenySensitiveFiles, len(profile.ManagedSensitiveFileDenyRules))

		rep := profile.InspectClaudeCodePrivacySettings(cfg)
		fmt.Printf("\n隔离档案同步状态 (%d/%d 已同步):\n", rep.Synced, len(rep.Profiles))
		for _, p := range rep.Profiles {
			mark := "✔"
			note := fmt.Sprintf("env=%d · deny=%d/%d", len(p.EnabledKeys), p.DenyRulesCount, len(profile.ManagedSensitiveFileDenyRules))
			if p.Error != "" {
				mark = "✖"
				note = "错误: " + p.Error
			} else if !p.Synced {
				mark = "!"
				note += " · 待同步"
			}
			fmt.Printf("  %s %-24s %s\n", mark, p.Profile, note)
		}

		hostSt := profile.InspectHostClaudePrivacySettings(cfg, "")
		hostMark := "✔ 已同步"
		if hostSt.Error != "" {
			hostMark = "✖ " + hostSt.Error
		} else if !hostSt.Synced {
			hostMark = "! 未同步（运行 `peaceclaude privacy sync --include-host` 可差量同步）"
		}
		fmt.Printf("\n宿主配置 (%s): %s (env=%d · deny=%d/%d)\n",
			hostSt.SettingsPath, hostMark, len(hostSt.EnabledKeys), hostSt.DenyRulesCount, len(profile.ManagedSensitiveFileDenyRules))
		return nil

	case "sync":
		includeHost := false
		for _, a := range args {
			if a == "--include-host" {
				includeHost = true
			} else {
				return fmt.Errorf("未知参数 %q（用法: peaceclaude privacy sync [--include-host]）", a)
			}
		}
		rep, syncErr := profile.ApplyClaudeCodePrivacySettings(cfg)
		fmt.Printf("✔ 隔离档案同步完成: 已同步 %d/%d · 本次更新 %d · 异常 %d\n",
			rep.Synced, len(rep.Profiles), rep.Updated, rep.Errors)
		if includeHost {
			hostSt, herr := profile.ApplyHostClaudePrivacySettings(cfg, "")
			if herr != nil {
				return herr
			}
			fmt.Printf("✔ 宿主配置已差量同步: %s (updated=%v · env=%d · deny=%d/%d)\n",
				hostSt.SettingsPath, hostSt.Updated, len(hostSt.EnabledKeys), hostSt.DenyRulesCount, len(profile.ManagedSensitiveFileDenyRules))
		}
		return syncErr

	case "docker-cmd":
		workDir := ""
		if len(args) > 0 {
			workDir = strings.TrimSpace(args[0])
		}
		var prof *profile.Profile
		if cfg.ActiveProfile != "" {
			if loaded, lerr := profile.Load(cfg, cfg.ActiveProfile); lerr == nil {
				prof = loaded
			}
		}
		fmt.Println(profile.BuildDockerIsolationCommand(cfg, prof, workDir))
		return nil

	default:
		return fmt.Errorf("用法: peaceclaude privacy <status|sync [--include-host]|docker-cmd [workdir]>")
	}
}
