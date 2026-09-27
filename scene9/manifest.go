package scene9

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Manifest 描述场景配置清单文件的结构
type Manifest struct {
	Version     string   `json:"version"`
	VersionCode int      `json:"versionCode"`
	Author      string   `json:"author"`
	ProjectURL  string   `json:"projectUrl"`
	Features    Features `json:"features"`
	Files       []string `json:"files"`
}

// Features 描述清单中的功能开关
type Features struct {
	Strict   bool `json:"strict"`
	Pedestal bool `json:"pedestal"`
	Reboot   bool `json:"reboot"`
	FAS      bool `json:"fas"`
}

// ParseManifest 从 JSON 字节流反序列化 Manifest
func ParseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// dos2Unix 将 DOS/Windows 风格的换行符 CRLF(\r\n) 转换为 Unix 风格 LF(\n)。
// 适用于下载后的 .sh 脚本，避免 Windows 换行导致 shell 解析异常。
func dos2Unix(data []byte) []byte {
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// cleanLegacyFiles 删除目录中符合特定前缀/后缀规则的历史文件。
// 对应 Kotlin 逻辑：删除 .json(manifest/profile/_ 开头)、.sh(powercfg/_ 开头)、
// .CONF(DDR_/FAS_/L3_/FPS_ 开头) 文件。
func cleanLegacyFiles(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		shouldDelete := false

		switch {
		case strings.HasSuffix(name, ".json") &&
			(strings.HasPrefix(name, "manifest") ||
				strings.HasPrefix(name, "profile_init") ||
				strings.HasPrefix(name, "profile") ||
				strings.HasPrefix(name, "_")):
			shouldDelete = true
		case strings.HasSuffix(name, ".sh") &&
			(strings.HasPrefix(name, "powercfg") ||
				strings.HasPrefix(name, "_")):
			shouldDelete = true
		case strings.HasSuffix(name, ".CONF") &&
			(strings.HasPrefix(name, "DDR_") ||
				strings.HasPrefix(name, "FAS_") ||
				strings.HasPrefix(name, "L3_") ||
				strings.HasPrefix(name, "FPS_")):
			shouldDelete = true
		}

		if shouldDelete {
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				return err
			}
		}
	}

	return nil
}
