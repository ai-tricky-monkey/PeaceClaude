package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/multiprofile"
)

func cmdRun(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return errors.New("用法: peaceclaude run <claude|codex|gemini|antigravity> [--profile P] [--dry-run] [-- <args...>]")
	}
	product := args[0]
	rest := args[1:]

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	var profName string
	var dryRun bool
	var passthrough []string
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		if a == "--" {
			passthrough = append(passthrough, rest[i+1:]...)
			break
		}
		if a == "--profile" && i+1 < len(rest) {
			profName = rest[i+1]
			i++
			continue
		}
		if strings.HasPrefix(a, "--profile=") {
			profName = strings.TrimPrefix(a, "--profile=")
			continue
		}
		if a == "--dry-run" {
			dryRun = true
			continue
		}
		passthrough = append(passthrough, rest[i:]...)
		break
	}
	return launcher.LaunchProductCLI(context.Background(), cfg, selfBinary(), product, profName, passthrough, dryRun)
}

func cmdProductProfile(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return errors.New("用法: peaceclaude product-profile <claude|codex|gemini|antigravity|cursor> [list|create <name>|use <name>|delete <name>] [--display-name N] [--note M] [--json]")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	prod, ok := multiprofile.ParseProduct(args[0])
	if !ok {
		return fmt.Errorf("未知产品 %q（可选: claude | codex | gemini | antigravity | cursor）", args[0])
	}
	rest := args[1:]
	sub := "list"
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		sub = strings.ToLower(strings.TrimSpace(rest[0]))
		rest = rest[1:]
	}

	fs := flag.NewFlagSet("product-profile", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	displayName := fs.String("display-name", "", "档案显示名称")
	note := fs.String("note", "", "档案备注")
	useNow := fs.Bool("use", false, "创建后立即设为当前使用")
	localOnly := fs.Bool("local", false, "跳过守护进程直接操作本地配置")
	positional, err := parseFlagsAfterPositional(fs, rest)
	if err != nil {
		return err
	}

	homeDir, _ := os.UserHomeDir()
	daemonAlive := false
	if !*localOnly {
		daemonAlive, _ = launcher.DaemonHealth(cfg)
	}

	switch sub {
	case "list", "ls":
		list, err := multiprofile.List(cfg, homeDir, prod)
		if err != nil {
			return err
		}
		if *asJSON {
			spec, _ := multiprofile.Spec(homeDir, prod)
			printJSON(map[string]any{
				"product":  prod,
				"spec":     spec,
				"active":   multiprofile.ActiveProfileName(cfg, prod),
				"profiles": list,
			})
			return nil
		}
		for _, p := range list {
			mark := " "
			if p.Active {
				mark = "*"
			}
			kind := "原生"
			if p.IsIsolated {
				kind = "隔离"
			}
			auth := "未登录"
			if p.AuthDetected {
				auth = "已检测凭据"
			}
			fmt.Printf("%s %-14s [%s] %-10s 路径=%s\n", mark, p.Name, kind, auth, p.Path)
		}
		return nil

	case "create", "add":
		if len(positional) == 0 {
			return fmt.Errorf("用法: peaceclaude product-profile %s create <name> [--display-name N] [--note M] [--use]", prod)
		}
		name := positional[0]
		var created *multiprofile.ProductProfile
		if daemonAlive {
			raw, err := daemonRequestWithTimeout(http.MethodPost, cfg, "/api/products/profiles/create", map[string]any{
				"product":      prod,
				"name":         name,
				"display_name": *displayName,
				"note":         *note,
				"use_now":      *useNow,
			}, 15*time.Second)
			if err != nil {
				return err
			}
			var resp struct {
				Profile multiprofile.ProductProfile `json:"profile"`
			}
			if uerr := json.Unmarshal(raw, &resp); uerr == nil {
				created = &resp.Profile
			}
		} else {
			p, err := multiprofile.Create(cfg, homeDir, prod, name, *displayName, *note)
			if err != nil {
				return err
			}
			if *useNow {
				if p2, uerr := multiprofile.Use(cfg, homeDir, prod, name); uerr == nil {
					p = p2
				}
				if serr := config.Save(cfg); serr != nil {
					return serr
				}
			}
			created = p
		}
		if *asJSON {
			printJSON(created)
			return nil
		}
		if created != nil {
			fmt.Printf("✔ 已创建 %s 档案 %q\n  生效路径: %s\n  启动命令: %s\n", prod, created.Name, created.Path, created.LaunchCommand)
		}
		return nil

	case "use", "switch":
		if len(positional) == 0 {
			return fmt.Errorf("用法: peaceclaude product-profile %s use <name>", prod)
		}
		name := positional[0]
		var used *multiprofile.ProductProfile
		var syncResults []integrations.ApplyResult
		if daemonAlive {
			raw, err := daemonRequestWithTimeout(http.MethodPost, cfg, "/api/products/profiles/use", map[string]any{
				"product": prod,
				"name":    name,
			}, 20*time.Second)
			if err != nil {
				return err
			}
			var resp struct {
				Profile     multiprofile.ProductProfile `json:"profile"`
				SyncResults []integrations.ApplyResult    `json:"sync_results"`
			}
			if uerr := json.Unmarshal(raw, &resp); uerr == nil {
				used = &resp.Profile
				syncResults = resp.SyncResults
			}
		} else {
			p, err := multiprofile.Use(cfg, homeDir, prod, name)
			if err != nil {
				return err
			}
			if err := config.Save(cfg); err != nil {
				return err
			}
			used = p
		}
		if *asJSON {
			printJSON(map[string]any{"profile": used, "sync_results": syncResults})
			return nil
		}
		fmt.Printf("✔ %s 当前档案已切换为: %s\n", prod, name)
		if used != nil {
			fmt.Printf("  生效路径: %s\n  启动命令: %s\n", used.Path, used.LaunchCommand)
		}
		if s := integrations.Summarize(syncResults); s != "" {
			fmt.Printf("工作台同步:\n%s\n", s)
		}
		return nil

	case "delete", "rm":
		if len(positional) == 0 {
			return fmt.Errorf("用法: peaceclaude product-profile %s delete <name>", prod)
		}
		name := positional[0]
		if daemonAlive {
			if _, err := daemonRequestWithTimeout(http.MethodPost, cfg, "/api/products/profiles/delete", map[string]any{
				"product": prod,
				"name":    name,
			}, 15*time.Second); err != nil {
				return err
			}
		} else {
			if err := multiprofile.Delete(cfg, homeDir, prod, name); err != nil {
				return err
			}
		}
		if *asJSON {
			printJSON(map[string]any{"ok": true, "product": prod, "deleted": name})
			return nil
		}
		fmt.Printf("✔ 已删除 %s 隔离档案 %q\n", prod, name)
		return nil

	default:
		return fmt.Errorf("未知子命令 %q（可用: list | create | use | delete）", sub)
	}
}
