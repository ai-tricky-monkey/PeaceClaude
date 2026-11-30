package chat

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	maxImageFileBytes = 25 << 20  // 25 MiB
	maxVideoFileBytes = 250 << 20 // 250 MiB
)

var AllowedMediaExtensions = map[string]struct {
	kind     string
	mimeType string
	maxBytes int64
}{
	".png":  {kind: "image", mimeType: "image/png", maxBytes: maxImageFileBytes},
	".jpg":  {kind: "image", mimeType: "image/jpeg", maxBytes: maxImageFileBytes},
	".jpeg": {kind: "image", mimeType: "image/jpeg", maxBytes: maxImageFileBytes},
	".webp": {kind: "image", mimeType: "image/webp", maxBytes: maxImageFileBytes},
	".gif":  {kind: "image", mimeType: "image/gif", maxBytes: maxImageFileBytes},
	".heic": {kind: "image", mimeType: "image/heic", maxBytes: maxImageFileBytes},
	".mp4":  {kind: "video", mimeType: "video/mp4", maxBytes: maxVideoFileBytes},
	".mov":  {kind: "video", mimeType: "video/quicktime", maxBytes: maxVideoFileBytes},
	".m4v":  {kind: "video", mimeType: "video/x-m4v", maxBytes: maxVideoFileBytes},
	".webm": {kind: "video", mimeType: "video/webm", maxBytes: maxVideoFileBytes},
}

var (
	urlExtractRe       = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)
	localPathExtractRe = regexp.MustCompile(`(?:file://)?(/[A-Za-z0-9._/@~+-]+\.(?:png|jpe?g|webp|gif|heic|mp4|mov|m4v|webm))`)
	sensitiveSegs      = map[string]bool{
		".ssh": true, ".aws": true, ".gnupg": true, ".kube": true,
		"keychains": true, ".netrc": true, ".npmrc": true,
	}
)

func classifyURLAttachment(rawURL string) (kind string, title string, mime string) {
	cleaned := strings.TrimRight(strings.TrimSpace(rawURL), ".,;:!?)>\"'")
	if cleaned == "" {
		return "", "", ""
	}
	noQuery := cleaned
	if idx := strings.IndexAny(noQuery, "?#"); idx >= 0 {
		noQuery = noQuery[:idx]
	}
	ext := strings.ToLower(filepath.Ext(noQuery))
	if spec, ok := AllowedMediaExtensions[ext]; ok {
		base := filepath.Base(noQuery)
		if base == "" || base == "." || base == "/" {
			base = spec.kind
		}
		return spec.kind, base, spec.mimeType
	}
	title = cleaned
	if idx := strings.Index(title, "://"); idx >= 0 {
		hostPart := title[idx+3:]
		if slash := strings.IndexByte(hostPart, '/'); slash >= 0 {
			title = hostPart[:slash]
		} else {
			title = hostPart
		}
	}
	return "web", title, "text/html"
}

// ExtractAttachments parses web URLs and verified local image/video paths from message text.
func ExtractAttachments(texts []string, extraAllowedRoots []string) []ChatAttachment {
	if len(texts) == 0 {
		return nil
	}
	var out []ChatAttachment
	seen := map[string]bool{}
	const maxPerMessage = 8

	for _, txt := range texts {
		if strings.TrimSpace(txt) == "" {
			continue
		}
		for _, m := range urlExtractRe.FindAllString(txt, 16) {
			cleaned := strings.TrimRight(strings.TrimSpace(m), ".,;:!?)>\"'")
			if cleaned == "" || seen["u:"+cleaned] {
				continue
			}
			kind, title, mime := classifyURLAttachment(cleaned)
			if kind == "" {
				continue
			}
			seen["u:"+cleaned] = true
			out = append(out, ChatAttachment{
				Kind:     kind,
				Title:    title,
				URL:      cleaned,
				MimeType: mime,
			})
			if len(out) >= maxPerMessage {
				return out
			}
		}

		for _, sub := range localPathExtractRe.FindAllStringSubmatch(txt, 12) {
			if len(sub) < 2 {
				continue
			}
			rawPath := sub[1]
			abs, mime, err := ResolveSafeMediaPath(rawPath, extraAllowedRoots)
			if err != nil {
				continue
			}
			if seen["p:"+abs] {
				continue
			}
			seen["p:"+abs] = true
			ext := strings.ToLower(filepath.Ext(abs))
			spec := AllowedMediaExtensions[ext]
			out = append(out, ChatAttachment{
				Kind:      spec.kind,
				Title:     filepath.Base(abs),
				LocalPath: abs,
				MimeType:  mime,
			})
			if len(out) >= maxPerMessage {
				return out
			}
		}
	}
	return out
}

// ResolveSafeMediaPath validates a local media file against extension, sensitive path, and allowed directory boundaries.
func ResolveSafeMediaPath(rawPath string, extraAllowedRoots []string) (string, string, error) {
	trimmed := strings.TrimSpace(rawPath)
	trimmed = strings.TrimPrefix(trimmed, "file://")
	if trimmed == "" || !filepath.IsAbs(trimmed) {
		return "", "", errors.New("媒体路径必须是绝对路径")
	}

	cleaned := filepath.Clean(trimmed)
	ext := strings.ToLower(filepath.Ext(cleaned))
	spec, ok := AllowedMediaExtensions[ext]
	if !ok {
		return "", "", fmt.Errorf("不支持的媒体文件类型: %s", ext)
	}

	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return "", "", fmt.Errorf("媒体文件不可访问: %w", err)
	}
	resolved = filepath.Clean(resolved)
	if !pathAllowedUnderRoots(resolved, extraAllowedRoots) {
		return "", "", errors.New("媒体路径超出允许的本地工作区或用户目录边界")
	}
	if hasSensitiveSegment(cleaned) || hasSensitiveSegment(resolved) {
		return "", "", errors.New("拒绝读取敏感目录内的媒体文件")
	}

	st, err := os.Stat(resolved)
	if err != nil {
		return "", "", fmt.Errorf("读取媒体文件失败: %w", err)
	}
	if st.IsDir() || !st.Mode().IsRegular() {
		return "", "", errors.New("目标路径不是普通媒体文件")
	}
	if st.Size() > spec.maxBytes {
		return "", "", fmt.Errorf("媒体文件过大（超过 %d MB 上限）", spec.maxBytes/(1<<20))
	}
	return resolved, spec.mimeType, nil
}

func pathAllowedUnderRoots(absTarget string, extraAllowedRoots []string) bool {
	var roots []string
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		roots = append(roots, filepath.Clean(home))
	}
	if tmp := strings.TrimSpace(os.TempDir()); tmp != "" {
		roots = append(roots, filepath.Clean(tmp))
	}
	roots = append(roots, "/tmp", "/private/tmp", "/var/folders", "/private/var/folders")
	roots = append(roots, extraAllowedRoots...)

	for _, r := range roots {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		cleanRoot := filepath.Clean(r)
		if evalRoot, err := filepath.EvalSymlinks(cleanRoot); err == nil {
			cleanRoot = filepath.Clean(evalRoot)
		}
		if cleanRoot == "/" {
			continue
		}
		if isSubPath(cleanRoot, absTarget) {
			return true
		}
	}
	return false
}

func isSubPath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func hasSensitiveSegment(p string) bool {
	norm := strings.ReplaceAll(p, "\\", "/")
	if strings.Contains(strings.ToLower(norm), "/.git/config") {
		return true
	}
	for _, seg := range strings.Split(norm, "/") {
		lower := strings.ToLower(strings.TrimSpace(seg))
		if lower == "" {
			continue
		}
		if sensitiveSegs[lower] {
			return true
		}
		if strings.HasPrefix(lower, ".env") {
			return true
		}
	}
	return false
}
