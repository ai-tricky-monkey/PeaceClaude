package profile

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func fillDerivedAppIDs(fp *Fingerprint) {
	if fp == nil {
		return
	}
	if strings.TrimSpace(fp.CLIMachineID) == "" && strings.TrimSpace(fp.DeviceUUID) != "" {
		sum := sha256.Sum256([]byte("cli-machine:" + fp.DeviceUUID + ":" + fp.MachineID))
		fp.CLIMachineID = hex.EncodeToString(sum[:])
	}
	if strings.TrimSpace(fp.DesktopAntID) == "" && strings.TrimSpace(fp.DeviceUUID) != "" {
		fp.DesktopAntID = base64.StdEncoding.EncodeToString([]byte(strings.ToLower(strings.TrimSpace(fp.DeviceUUID))))
	}
}

func isPrintableASCII(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func writeFileAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	renamed = true
	return nil
}

// CaptureAppIdentity reads existing real app-layer identifiers from the profile's
// isolated .claude.json (machineID, userID) and desktop-data/ant-did, falling back
// to deterministic values derived from Fingerprint.DeviceUUID when missing.
// Returns changed=true when profile.json was updated.
func CaptureAppIdentity(prof *Profile) (bool, error) {
	if prof == nil || strings.TrimSpace(prof.Name) == "" {
		return false, fmt.Errorf("profile is required")
	}
	if err := ValidateName(prof.Name); err != nil {
		return false, err
	}
	metaPath := MetaPath(prof.Name)
	var disk Profile
	if raw, err := os.ReadFile(metaPath); err == nil {
		_ = json.Unmarshal(raw, &disk)
	}
	if disk.Name == "" {
		disk = *prof
	}
	if disk.Fingerprint.DeviceUUID == "" {
		disk.Fingerprint = GenerateFingerprint()
	}

	orig := disk.Fingerprint
	cliDir := prof.CLIConfigDir
	if cliDir == "" {
		cliDir = filepath.Join(Dir(prof.Name), "claude-config")
	}
	desktopDir := prof.DesktopDir
	if desktopDir == "" {
		desktopDir = filepath.Join(Dir(prof.Name), "desktop-data")
	}

	// Read existing .claude.json identity fields (never overwrite real IDs).
	claudeJSONPath := filepath.Join(cliDir, ".claude.json")
	if raw, err := os.ReadFile(claudeJSONPath); err == nil && len(raw) > 0 {
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			if mid, ok := m["machineID"].(string); ok {
				if clean := strings.TrimSpace(mid); clean != "" {
					disk.Fingerprint.CLIMachineID = clean
				}
			}
			if uid, ok := m["userID"].(string); ok {
				if clean := strings.TrimSpace(uid); clean != "" {
					disk.Fingerprint.CLIUserID = clean
				}
			}
		}
	}

	// Read existing desktop-data/ant-did (typically 48-char ASCII base64 without trailing newline).
	antPath := filepath.Join(desktopDir, "ant-did")
	if raw, err := os.ReadFile(antPath); err == nil && len(raw) > 0 {
		clean := strings.TrimSpace(string(raw))
		if len(clean) > 0 && len(clean) <= 128 && isPrintableASCII(clean) {
			disk.Fingerprint.DesktopAntID = clean
		}
	}

	fillDerivedAppIDs(&disk.Fingerprint)
	prof.Fingerprint = disk.Fingerprint

	if disk.Fingerprint == orig {
		return false, nil
	}
	if err := writeProfileMeta(&disk); err != nil {
		return false, err
	}
	return true, nil
}

// ApplyAppIdentity merges the profile's app-layer identifiers into the isolated
// .claude.json (preserving all unrelated fields) and desktop-data/ant-did (no newline).
// Returns the list of written relative paths.
func ApplyAppIdentity(prof *Profile) ([]string, error) {
	if prof == nil || strings.TrimSpace(prof.Name) == "" {
		return nil, fmt.Errorf("profile is required")
	}
	if err := ValidateName(prof.Name); err != nil {
		return nil, err
	}
	fillDerivedAppIDs(&prof.Fingerprint)

	cliDir := prof.CLIConfigDir
	if cliDir == "" {
		cliDir = filepath.Join(Dir(prof.Name), "claude-config")
	}
	desktopDir := prof.DesktopDir
	if desktopDir == "" {
		desktopDir = filepath.Join(Dir(prof.Name), "desktop-data")
	}
	var written []string

	if strings.TrimSpace(prof.Fingerprint.CLIMachineID) != "" || strings.TrimSpace(prof.Fingerprint.CLIUserID) != "" {
		claudeJSONPath := filepath.Join(cliDir, ".claude.json")
		data := map[string]any{}
		if raw, err := os.ReadFile(claudeJSONPath); err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &data); err != nil {
				return written, fmt.Errorf("parse %s: %w", claudeJSONPath, err)
			}
		}
		changed := false
		if mid := strings.TrimSpace(prof.Fingerprint.CLIMachineID); mid != "" {
			if cur, _ := data["machineID"].(string); cur != mid {
				data["machineID"] = mid
				changed = true
			}
		}
		if uid := strings.TrimSpace(prof.Fingerprint.CLIUserID); uid != "" {
			if cur, _ := data["userID"].(string); cur != uid {
				data["userID"] = uid
				changed = true
			}
		}
		if changed {
			out, err := json.MarshalIndent(data, "", "  ")
			if err != nil {
				return written, err
			}
			if err := writeFileAtomic0600(claudeJSONPath, append(out, '\n')); err != nil {
				return written, err
			}
			written = append(written, "claude-config/.claude.json")
		}
	}

	if antID := strings.TrimSpace(prof.Fingerprint.DesktopAntID); antID != "" {
		if !isPrintableASCII(antID) || len(antID) > 128 {
			return written, fmt.Errorf("invalid desktop_ant_id format")
		}
		antPath := filepath.Join(desktopDir, "ant-did")
		existing, err := os.ReadFile(antPath)
		if err != nil || string(existing) != antID {
			if err := writeFileAtomic0600(antPath, []byte(antID)); err != nil {
				return written, err
			}
			written = append(written, "desktop-data/ant-did")
		}
	}
	return written, nil
}

// SaveSyncedMeta persists metadata pulled from the cloud sync repository while
// keeping local filesystem directory fields untouched.
func SaveSyncedMeta(p *Profile) error {
	if p == nil {
		return fmt.Errorf("profile is nil")
	}
	if err := ValidateName(p.Name); err != nil {
		return err
	}
	var disk Profile
	if raw, err := os.ReadFile(MetaPath(p.Name)); err == nil {
		_ = json.Unmarshal(raw, &disk)
	}
	disk.Name = p.Name
	disk.DisplayName = p.DisplayName
	disk.AvatarID = p.AvatarID
	disk.Note = p.Note
	disk.ExpectedIP = p.ExpectedIP
	disk.Timezone = p.Timezone
	disk.Language = p.Language
	disk.ManualPlan = p.ManualPlan
	disk.ManualRegisteredAt = p.ManualRegisteredAt
	disk.ManualLocked = p.ManualLocked
	if p.Fingerprint.DeviceUUID != "" {
		disk.Fingerprint = p.Fingerprint
	}
	fillDerivedAppIDs(&disk.Fingerprint)
	if disk.CreatedAt.IsZero() {
		if !p.CreatedAt.IsZero() {
			disk.CreatedAt = p.CreatedAt
		} else {
			disk.CreatedAt = time.Now().UTC()
		}
	}
	if !p.UpdatedAt.IsZero() {
		disk.UpdatedAt = p.UpdatedAt
	} else {
		disk.UpdatedAt = time.Now().UTC()
	}
	return writeProfileMeta(&disk)
}
