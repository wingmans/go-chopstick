package appdata

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// ErrLocked means another process owns the application data root.
var ErrLocked = errors.New("application data is already in use")

// MaintenanceLock is exclusive for setup and shared by live services.
// Keep the original filename so existing binaries still coordinate.
const MaintenanceLock = "chopd.lock"

// Lock owns an advisory process lock until Close is called.
type Lock struct {
	file *os.File
}

// AcquireLock obtains an exclusive, non-blocking lock for path.
func AcquireLock(path string) (*Lock, error) {
	return acquireLock(path, unix.LOCK_EX)
}

// AcquireServiceLocks holds the shared maintenance lock and an exclusive role lock.
func AcquireServiceLocks(role string) (func() error, error) {
	maintenance, err := acquireLock(Path(MaintenanceLock), unix.LOCK_SH)
	if err != nil {
		return nil, fmt.Errorf("start %s during maintenance: %w", role, err)
	}

	service, err := AcquireLock(Path(role + ".lock"))
	if err != nil {
		_ = maintenance.Close()

		return nil, fmt.Errorf("start %s: %w", role, err)
	}

	return func() error {
		return errors.Join(service.Close(), maintenance.Close())
	}, nil
}

func acquireLock(path string, mode int) (*Lock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create lock directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open application lock: %w", err)
	}

	if err := unix.Flock(int(file.Fd()), mode|unix.LOCK_NB); err != nil {
		_ = file.Close()

		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, ErrLocked
		}

		return nil, fmt.Errorf("acquire application lock: %w", err)
	}

	return &Lock{file: file}, nil
}

// Close releases the process lock.
func (l *Lock) Close() error {
	unlockErr := unix.Flock(int(l.file.Fd()), unix.LOCK_UN)
	closeErr := l.file.Close()

	return errors.Join(unlockErr, closeErr)
}
