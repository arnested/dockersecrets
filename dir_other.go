//go:build !windows

package dockersecrets

import (
	"io/fs"
	"os"
)

// Dir is the directory where Docker puts the secrets. It is
// C:\ProgramData\Docker\secrets on Windows and /run/secrets on all other
// systems.
const Dir = "/run/secrets"

func secretsFS() fs.FS {
	return os.DirFS(Dir)
}
