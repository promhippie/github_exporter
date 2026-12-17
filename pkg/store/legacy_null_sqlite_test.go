//go:build sqlite

package store

import (
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
)

func (s *sqliteStore) testHandle() *sqlx.DB { return s.handle }

func TestLegacyNullColumnsSQLite(t *testing.T) {
	runLegacyNullColumns(t, "sqlite://"+filepath.Join(t.TempDir(), "legacy.db"))
}
