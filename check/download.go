package check

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// download downloads a file from the URL and stores it in the temporary
// directory as name. If the URL ends with .gz the file is gunzipped. It
// returns the path to the stored file. If the file already exists its path is
// returned and nothing is downloaded.
func download(URL, name string) (string, error) {
	dir := filepath.Join(os.TempDir(), "ipinfo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dstPath := filepath.Join(dir, name)

	if _, err := os.Stat(dstPath); err == nil {
		return dstPath, nil // File already exists, skipping download.
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err // Handle unexpected errors (e.g., permission issues).
	}

	resp, err := http.Get(URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("can't download %v: %v", URL, resp.Status)
	}

	var r io.Reader = resp.Body
	if strings.HasSuffix(URL, ".gz") {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return "", err
		}
		defer gzReader.Close()
		r = gzReader
	}

	// Write to a temp file and then rename it so
	// a partial download never ends up at dstPath.
	tmpFile, err := os.CreateTemp(dir, name+".*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name()) // No-op once renamed.

	if _, err := io.Copy(tmpFile, r); err != nil {
		tmpFile.Close()
		return "", err
	}
	if err := tmpFile.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpFile.Name(), dstPath); err != nil {
		return "", err
	}

	return dstPath, nil
}
