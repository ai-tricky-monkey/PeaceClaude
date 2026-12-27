package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const desktopRequirement = `identifier "com.anthropic.claudefordesktop" and anchor apple generic and certificate leaf[subject.OU] = "Q6L2SF6YDW"`

func macBundlePath(spec *DesktopSpec) string {
	return strings.TrimSuffix(spec.Binary, "/Contents/MacOS/Claude")
}

func verifyMacDesktop(ctx context.Context, spec *DesktopSpec) error {
	bundle := macBundlePath(spec)
	if !filepath.IsAbs(bundle) || filepath.Ext(bundle) != ".app" || bundle == spec.Binary {
		return errors.New("Claude Desktop 必须指向绝对路径的 .app 应用包")
	}
	check, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(check, "/usr/bin/codesign", "--verify", "--strict", "-R="+desktopRequirement, bundle).Run(); err != nil {
		return fmt.Errorf("无法验证 Claude Desktop 的 Anthropic 签名 (%s): %w", bundle, err)
	}
	return nil
}

// LaunchServices makes the signed GUI application responsible for its own TCC
// requests. Executing Contents/MacOS/Claude directly attributes them to the daemon.
// Use the system AppKit bridge so universal builds continue to work without cgo.
// Arguments (including login URLs) and environment go through stdin only.
const macDesktopLauncher = `
ObjC.import("AppKit");
function run() {
    const data = $.NSFileHandle.fileHandleWithStandardInput.readDataToEndOfFile;
    const input = JSON.parse(ObjC.unwrap($.NSString.alloc.initWithDataEncoding(data, $.NSUTF8StringEncoding)));
    const url = $.NSURL.fileURLWithPath(input.bundle);
    const options = $.NSWorkspaceOpenConfiguration.configuration;
    options.createsNewApplicationInstance = true;
    options.allowsRunningApplicationSubstitution = false;
    options.promptsUserIfNeeded = false;
    options.arguments = input.args;
    options.environment = input.env;
    let result;
    $.NSWorkspace.sharedWorkspace.openApplicationAtURLConfigurationCompletionHandler(url, options, function(app, error) {
        if (!app || !(app.processIdentifier > 1)) {
            result = "error " + (error ? error.code : -1);
        } else if (ObjC.unwrap(app.executableURL.path) !== input.binary) {
            result = "unexpected executable";
        } else {
            result = String(app.processIdentifier);
        }
    });
    while (result === undefined) {
        $.NSRunLoop.currentRunLoop.runUntilDate($.NSDate.dateWithTimeIntervalSinceNow(0.05));
    }
    return result;
}`

func macDesktopCommand(ctx context.Context, spec *DesktopSpec) (*exec.Cmd, error) {
	env := make(map[string]string, len(spec.Env))
	for _, entry := range spec.Env {
		if k, v, ok := strings.Cut(entry, "="); ok && k != "" {
			env[k] = v
		}
	}
	payload, err := json.Marshal(map[string]any{
		"bundle": macBundlePath(spec), "binary": spec.Binary, "args": spec.Args, "env": env,
	})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", macDesktopLauncher)
	cmd.Stdin = bytes.NewReader(payload)
	return cmd, nil
}

func launchMacDesktop(ctx context.Context, spec *DesktopSpec) (int, error) {
	launch, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd, err := macDesktopCommand(launch, spec)
	if err != nil {
		return 0, err
	}
	out, err := cmd.Output()
	if err != nil {
		if launch.Err() != nil {
			err = launch.Err()
		}
		return 0, fmt.Errorf("Claude Desktop LaunchServices 启动失败: %w", err)
	}
	reply := strings.TrimSpace(string(out))
	pid, err := strconv.Atoi(reply)
	if err != nil || pid <= 1 {
		return 0, fmt.Errorf("Claude Desktop LaunchServices 未返回有效进程 (%s)", reply)
	}

	// The bridge has exited. Check the actual app after Electron startup.
	select {
	case <-launch.Done():
		return 0, launch.Err()
	case <-time.After(1500 * time.Millisecond):
	}
	line, err := exec.CommandContext(launch, "/bin/ps", "-ww", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	if err != nil {
		return 0, fmt.Errorf("Claude Desktop 启动后提前退出 (PID %d): %w", pid, err)
	}
	if !matchesMacDesktop(spec, strings.TrimSpace(string(line))) {
		return 0, fmt.Errorf("Claude Desktop 进程路径或隔离参数校验失败 (PID %d)", pid)
	}
	return pid, nil
}

func matchesMacDesktop(spec *DesktopSpec, line string) bool {
	if !strings.HasPrefix(line, spec.Binary+" ") || ExtractUserDataDir(line) != filepath.Clean(spec.DataDir) {
		return false
	}
	for _, arg := range spec.Args {
		if strings.HasPrefix(arg, "--") && !strings.Contains(" "+line+" ", " "+arg+" ") {
			return false
		}
	}
	return true
}
