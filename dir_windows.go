package dockersecrets

import (
	"io/fs"
	"os"
)

// Dir is the directory where Docker puts the secrets. It is
// C:\ProgramData\Docker\secrets on Windows and /run/secrets on all other
// systems.
const Dir = `C:\ProgramData\Docker\secrets`

// composeDir is the directory where Docker Compose puts the secrets. Compose
// uses /run/secrets in all containers, and in a Windows container that is a
// directory on drive C.
const composeDir = `C:\run\secrets`

func secretsFS() fs.FS {
	return fallbackFS{os.DirFS(Dir), os.DirFS(composeDir)}
}
