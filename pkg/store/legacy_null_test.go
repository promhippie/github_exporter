package store

import (
	"io"
	"log/slog"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
)

type testHandler interface {
	testHandle() *sqlx.DB
}

func (s *postgresStore) testHandle() *sqlx.DB { return s.handle }
func (s *mysqlStore) testHandle() *sqlx.DB    { return s.handle }

// runLegacyNullColumns ensures rows written before the nullable columns were
// introduced (environment, custom_properties, runner_group_name) can still be
// read back after upgrading.
func runLegacyNullColumns(t *testing.T, dsn string) {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	st, err := New(dsn, logger)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	if _, err := st.Open(); err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := st.Migrate(); err != nil {
		t.Fatalf("failed to migrate store: %v", err)
	}

	runLegacyNullBody(t, st, st.(testHandler).testHandle())
}

func runLegacyNullBody(t *testing.T, st Store, handle *sqlx.DB) {
	t.Helper()

	ts := strconv.FormatInt(time.Now().Unix(), 10)

	// Insert rows the way pre-upgrade versions did: without the new columns.
	statements := []string{
		`INSERT INTO workflow_runs (owner, repo, workflow_id, number, attempt, event, name, title, status, branch, sha, identifier, actor, created_at, updated_at, started_at)
			VALUES ('acme', 'widgets', 1, 1, 1, 'push', 'ci', 'title', 'completed', 'main', 'abc', 1, 'bob', ` + ts + `, ` + ts + `, ` + ts + `)`,
		`INSERT INTO workflow_jobs (owner, repo, name, status, branch, sha, conclusion, labels, identifier, run_id, run_attempt, created_at, started_at, completed_at, runner_id, runner_name, runner_group_id, runner_group_name, workflow_name)
			VALUES ('acme', 'widgets', 'build', 'completed', 'main', 'abc', 'success', 'self-hosted', 1, 1, 1, ` + ts + `, ` + ts + `, ` + ts + `, 1, 'r1', 1, 'default', 'ci')`,
		`INSERT INTO workflow_job_completions (owner, repo, identifier, run_attempt, workflow_name, name, conclusion, duration_seconds, recorded_at, queue_duration_seconds)
			VALUES ('acme', 'widgets', 1, 1, 'ci', 'build', 'success', 5.0, ` + ts + `, 2.0)`,
		// A second completion with a NULL group must merge with an empty one.
		`INSERT INTO workflow_job_completions (owner, repo, identifier, run_attempt, workflow_name, name, conclusion, duration_seconds, recorded_at, queue_duration_seconds, runner_group_name)
			VALUES ('acme', 'widgets', 2, 1, 'ci', 'build', 'success', 5.0, ` + ts + `, 2.0, '')`,
	}

	for _, stmt := range statements {
		if _, err := handle.Exec(stmt); err != nil {
			t.Fatalf("failed to insert legacy row: %v", err)
		}
	}

	runs, err := st.GetWorkflowRuns(time.Hour)
	if err != nil || len(runs) != 1 {
		t.Fatalf("expected 1 run, got %d (err: %v)", len(runs), err)
	}

	jobs, err := st.GetWorkflowJobs(time.Hour)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d (err: %v)", len(jobs), err)
	}

	queues, err := st.GetWorkflowJobQueueDurations()
	if err != nil || len(queues) != 1 {
		t.Fatalf("expected 1 merged queue aggregate, got %d (err: %v)", len(queues), err)
	}

	if queues[0].Count != 2 {
		t.Errorf("expected count 2, got %d", queues[0].Count)
	}
}

func TestLegacyNullColumnsPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}

	runLegacyNullColumns(t, dsn)
}

func TestLegacyNullColumnsMySQL(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN not set")
	}

	runLegacyNullColumns(t, dsn)
}
