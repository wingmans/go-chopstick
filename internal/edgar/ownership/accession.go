package ownership

import (
	"fmt"
	"path/filepath"
	"strings"
)

// AccessionFromPath validates the accession encoded in an SEC submission filename.
func AccessionFromPath(path string) (string, error) {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	parts := strings.Split(base, "-")
	if len(parts) != 3 || len(parts[0]) != 10 || len(parts[1]) != 2 ||
		len(parts[2]) != 6 {
		return "", fmt.Errorf("invalid accession path %q", path)
	}

	for _, part := range parts {
		if strings.Trim(part, "0123456789") != "" {
			return "", fmt.Errorf("invalid accession path %q", path)
		}
	}

	return base, nil
}
