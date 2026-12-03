package jobs

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// recorder stands in for the database and records what was run.
type recorder struct {
	sql  []string
	args [][]any
}

func (r *recorder) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.sql = append(r.sql, strings.Join(strings.Fields(sql), " "))
	r.args = append(r.args, args)
	return pgconn.NewCommandTag("UPDATE 0"), nil
}

func TestRecoverJobsDropsExhaustedJobsFirst(t *testing.T) {
	var db recorder
	if err := recoverJobs(context.Background(), &db); err != nil {
		t.Fatal(err)
	}
	// The jobs that used up their attempts must be marked done and deleted
	// before the rest go back to pending, or they would run again.
	want := []string{
		"UPDATE files SET thumb_done = true",
		"UPDATE files SET ml_done = true",
		"DELETE FROM jobs WHERE status = 'running' AND attempts >= $1",
		"UPDATE jobs SET status = 'pending' WHERE status = 'running'",
	}
	if len(db.sql) != len(want) {
		t.Fatalf("ran %d statements, want %d: %q", len(db.sql), len(want), db.sql)
	}
	for i, prefix := range want {
		if !strings.HasPrefix(db.sql[i], prefix) {
			t.Errorf("statement %d is %q, want it to start with %q", i, db.sql[i], prefix)
		}
	}
	for i, sql := range db.sql[:3] {
		if !strings.Contains(sql, "status = 'running' AND attempts >= $1") {
			t.Errorf("statement %d does not select exhausted running jobs: %q", i, sql)
		}
		if len(db.args[i]) != 1 || db.args[i][0] != maxAttempts {
			t.Errorf("statement %d has arguments %v, want [%d]", i, db.args[i], maxAttempts)
		}
	}
}
