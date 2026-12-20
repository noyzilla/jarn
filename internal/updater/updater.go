package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"jarn/internal/version"
)

const (
	defaultRepo        = "noyzilla/jarn"
	defaultAPIBaseURL  = "https://api.github.com"
	defaultDownloadURL = "https://github.com"
)

// Options configures a CLI self-update check or execution.
type Options struct {
	CurrentVersion  string
	TargetVersion   string
	CheckOnly       bool
	Targets         []string
	NoRules         bool
	Repo            string
	APIBaseURL      string
	DownloadBaseURL string
	ExecutablePath  string
	HomeDir         string
	GOOS            string
	GOARCH          string
	HTTPClient      *http.Client
	RunSync         func(exePath string, targets []string, noRules bool) error
}

// Result reports the outcome of `jarn update` or `jarn update --check`.
type Result struct {
	CurrentVersion string `json:"current_version"`
	BundleVersion  string `json:"bundle_version,omitempty"`
	TargetVersion  string `json:"target_version"`
	UpToDate       bool   `json:"up_to_date"`
	Updated        bool   `json:"updated"`
	Synced         bool   `json:"synced"`
	BinaryPath     string `json:"binary_path,omitempty"`
	AssetName      string `json:"asset_name,omitempty"`
	Detail         string `json:"detail"`
}

// AssetName maps Go runtime OS and architecture names to release binary filenames.
func AssetName(goos, goarch string) (string, error) {
	switch goos {
	case "darwin", "linux", "windows":
	default:
		return "", fmt.Errorf("unsupported OS %q (supported: darwin, linux, windows)", goos)
	}
	switch goarch {
	case "arm64", "amd64":
	default:
		return "", fmt.Errorf("unsupported architecture %q (supported: arm64, amd64)", goarch)
	}
	name := "jarn-" + goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name, nil
}

// VerifyChecksum validates filePath against checksums.txt fail-closed.
func VerifyChecksum(filePath, assetName, checksumPath string) error {
	raw, err := os.ReadFile(checksumPath)
	if err != nil {
		return fmt.Errorf("reading checksums.txt: %w", err)
	}
	expected := ""
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		cand := strings.TrimPrefix(strings.TrimPrefix(fields[1], "*"), "./")
		if cand == assetName {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return fmt.Errorf("checksums.txt missing entry for %s", assetName)
	}
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("opening downloaded binary: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("hashing downloaded binary: %w", err)
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return fmt.Errorf("SHA-256 mismatch for %s (expected %s, got %s)", assetName, expected, actual)
	}
	return nil
}

// Run checks or installs the requested Jarn release binary and triggers global sync.
func Run(opts Options) (Result, error) {
	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := opts.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	assetName, err := AssetName(goos, goarch)
	if err != nil {
		return Result{}, err
	}

	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = strings.TrimSpace(os.Getenv("JARN_REPO"))
	}
	if repo == "" {
		repo = defaultRepo
	}

	customAPI := opts.APIBaseURL != "" || os.Getenv("JARN_API_URL") != ""
	apiBase := strings.TrimSpace(opts.APIBaseURL)
	if apiBase == "" {
		apiBase = strings.TrimSpace(os.Getenv("JARN_API_URL"))
	}
	if apiBase == "" {
		apiBase = defaultAPIBaseURL
	}
	apiBase = strings.TrimRight(apiBase, "/")

	customDL := opts.DownloadBaseURL != "" || os.Getenv("JARN_DOWNLOAD_URL") != ""
	dlBase := strings.TrimSpace(opts.DownloadBaseURL)
	if dlBase == "" {
		dlBase = strings.TrimSpace(os.Getenv("JARN_DOWNLOAD_URL"))
	}
	if dlBase == "" {
		dlBase = defaultDownloadURL
	}
	dlBase = strings.TrimRight(dlBase, "/")

	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	curRaw := strings.TrimPrefix(strings.TrimSpace(opts.CurrentVersion), "v")
	if curRaw == "" {
		curRaw = "dev"
	}

	homeDir := opts.HomeDir
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	bundleVer := ""
	if homeDir != "" {
		if b, readErr := os.ReadFile(filepath.Join(homeDir, ".jarn", "VERSION")); readErr == nil {
			bundleVer = strings.TrimPrefix(strings.TrimSpace(string(b)), "v")
		}
	}

	targetSV, err := resolveTargetVersion(client, apiBase, repo, opts.TargetVersion, curRaw, !customAPI)
	if err != nil {
		return Result{}, err
	}

	binaryUpToDate := false
	if curRaw != "dev" {
		if curSV, parseErr := version.Parse(curRaw); parseErr == nil {
			if opts.TargetVersion == "" {
				binaryUpToDate = curSV.Compare(targetSV) >= 0
			} else {
				binaryUpToDate = curSV.Compare(targetSV) == 0
			}
		}
	}
	bundleMatches := bundleVer != "" && bundleVer == curRaw
	upToDate := binaryUpToDate && (homeDir == "" || bundleMatches)

	res := Result{
		CurrentVersion: curRaw,
		BundleVersion:  bundleVer,
		TargetVersion:  targetSV.Raw,
		UpToDate:       upToDate,
		AssetName:      assetName,
	}

	if opts.CheckOnly {
		if upToDate {
			res.Detail = fmt.Sprintf("jarn is up to date (%s)", curRaw)
		} else if binaryUpToDate && !bundleMatches {
			res.Detail = fmt.Sprintf("jarn binary is at %s, but ~/.jarn/VERSION is %q (run: jarn update)", curRaw, bundleVer)
		} else {
			res.Detail = fmt.Sprintf("update available: %s -> %s (run: jarn update)", curRaw, targetSV.Raw)
		}
		return res, nil
	}

	exePath, err := resolveExecutablePath(opts.ExecutablePath)
	if err != nil {
		return res, err
	}
	res.BinaryPath = exePath
	_ = os.Remove(exePath + ".old")

	runSync := opts.RunSync
	if runSync == nil {
		runSync = defaultRunSync
	}

	if binaryUpToDate {
		if upToDate && len(opts.Targets) == 0 && !opts.NoRules {
			res.Detail = fmt.Sprintf("jarn is already up to date (%s)", curRaw)
			return res, nil
		}
		if err := runSync(exePath, opts.Targets, opts.NoRules); err != nil {
			return res, err
		}
		res.UpToDate = true
		res.Synced = true
		res.BundleVersion = curRaw
		res.Detail = fmt.Sprintf("jarn binary already at %s; synced global bundle", curRaw)
		return res, nil
	}

	// Stage downloads inside the binary's parent directory so os.Rename stays on the same filesystem.
	parentDir := filepath.Dir(exePath)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return res, fmt.Errorf("preparing binary directory %s: %w", parentDir, err)
	}
	tmpDir, err := os.MkdirTemp(parentDir, ".jarn-update-*")
	if err != nil {
		return res, fmt.Errorf("creating staging directory in %s: %w", parentDir, err)
	}
	defer os.RemoveAll(tmpDir)

	tag := "v" + targetSV.Raw
	tmpBin := filepath.Join(tmpDir, assetName)
	tmpChecksums := filepath.Join(tmpDir, "checksums.txt")

	if err := downloadReleaseAssets(client, dlBase, repo, tag, assetName, tmpDir, tmpBin, tmpChecksums, curRaw, !customDL); err != nil {
		return res, err
	}
	if err := VerifyChecksum(tmpBin, assetName, tmpChecksums); err != nil {
		return res, err
	}
	if err := replaceExecutable(tmpBin, exePath, goos); err != nil {
		return res, fmt.Errorf("replacing %s: %w", exePath, err)
	}

	if err := runSync(exePath, opts.Targets, opts.NoRules); err != nil {
		return res, err
	}

	res.Updated = true
	res.Synced = true
	res.UpToDate = true
	res.BundleVersion = targetSV.Raw
	res.Detail = fmt.Sprintf("updated jarn %s -> %s and synced global bundle", curRaw, targetSV.Raw)
	return res, nil
}

func resolveTargetVersion(client *http.Client, apiBase, repo, explicitTarget, curVer string, allowGHFallback bool) (version.SemVer, error) {
	if strings.TrimSpace(explicitTarget) != "" {
		return version.Parse(explicitTarget)
	}
	url := fmt.Sprintf("%s/repos/%s/releases/latest", apiBase, repo)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return version.SemVer{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "jarn-cli/"+curVer)

	var tagName string
	resp, httpErr := client.Do(req)
	if httpErr == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var payload struct {
				TagName string `json:"tag_name"`
			}
			if decErr := json.NewDecoder(resp.Body).Decode(&payload); decErr == nil && strings.TrimSpace(payload.TagName) != "" {
				tagName = strings.TrimSpace(payload.TagName)
			}
		}
	}

	if tagName == "" && allowGHFallback {
		if ghPath, lookErr := exec.LookPath("gh"); lookErr == nil {
			out, ghErr := exec.Command(ghPath, "api", fmt.Sprintf("repos/%s/releases/latest", repo)).Output()
			if ghErr == nil {
				var payload struct {
					TagName string `json:"tag_name"`
				}
				if decErr := json.Unmarshal(out, &payload); decErr == nil && strings.TrimSpace(payload.TagName) != "" {
					tagName = strings.TrimSpace(payload.TagName)
				}
			}
		}
	}

	if tagName == "" {
		if httpErr != nil {
			return version.SemVer{}, fmt.Errorf("resolving latest release for %s: %w", repo, httpErr)
		}
		return version.SemVer{}, fmt.Errorf("could not resolve latest release tag for %s", repo)
	}
	return version.Parse(tagName)
}

func downloadReleaseAssets(client *http.Client, dlBase, repo, tag, assetName, tmpDir, tmpBin, tmpChecksums, curVer string, allowGHFallback bool) error {
	baseURL := fmt.Sprintf("%s/%s/releases/download/%s", dlBase, repo, tag)
	binErr := downloadFile(client, baseURL+"/"+assetName, tmpBin, curVer)
	sumErr := downloadFile(client, baseURL+"/checksums.txt", tmpChecksums, curVer)
	if binErr == nil && sumErr == nil {
		return nil
	}

	if allowGHFallback {
		if ghPath, lookErr := exec.LookPath("gh"); lookErr == nil {
			_ = os.Remove(tmpBin)
			_ = os.Remove(tmpChecksums)
			cmd := exec.Command(ghPath, "release", "download", tag, "--repo", repo, "--pattern", assetName, "--pattern", "checksums.txt", "--dir", tmpDir)
			if out, ghErr := cmd.CombinedOutput(); ghErr == nil {
				return nil
			} else {
				return fmt.Errorf("downloading release %s via gh failed: %w (%s)", tag, ghErr, strings.TrimSpace(string(out)))
			}
		}
	}
	if binErr != nil {
		return fmt.Errorf("downloading %s (%s): %w", assetName, tag, binErr)
	}
	return fmt.Errorf("downloading checksums.txt (%s): %w", tag, sumErr)
}

func downloadFile(client *http.Client, url, destPath, curVer string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "jarn-cli/"+curVer)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, copyErr := io.Copy(f, resp.Body); copyErr != nil {
		_ = f.Close()
		return copyErr
	}
	return f.Close()
}

func resolveExecutablePath(override string) (string, error) {
	if strings.TrimSpace(override) != "" {
		return override, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locating current jarn executable: %w", err)
	}
	if resolved, evalErr := filepath.EvalSymlinks(exe); evalErr == nil {
		return resolved, nil
	}
	return exe, nil
}

func replaceExecutable(tmpBin, exePath, goos string) error {
	if err := os.Chmod(tmpBin, 0o755); err != nil {
		return err
	}
	// Windows locks running executables against direct overwrite, but permits renaming the active file first.
	if goos == "windows" {
		oldPath := exePath + ".old"
		_ = os.Remove(oldPath)
		if _, statErr := os.Stat(exePath); statErr == nil {
			if err := os.Rename(exePath, oldPath); err != nil {
				return err
			}
			if err := os.Rename(tmpBin, exePath); err != nil {
				_ = os.Rename(oldPath, exePath)
				return err
			}
			_ = os.Remove(oldPath)
			return nil
		}
	}
	return os.Rename(tmpBin, exePath)
}

func defaultRunSync(exePath string, targets []string, noRules bool) error {
	args := []string{"sync"}
	if len(targets) > 0 {
		args = append(args, "--targets", strings.Join(targets, ","))
	}
	if noRules {
		args = append(args, "--no-rules")
	}
	cmd := exec.Command(exePath, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("running sync with updated jarn failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
