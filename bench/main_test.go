package bench

import (
	"os"
	"testing"

	"git.miko.gs/gocrud/pkg/gocrudtest"
)

func TestMain(m *testing.M) {
	code := m.Run()

	for _, e := range []*env{sqliteEnv, postgresEnv} {
		if e != nil {
			_ = e.db.Close()
		}
	}
	for _, db := range fakeDBs {
		_ = db.Close()
	}
	os.Exit(gocrudtest.CheckLeaks(code))
}
