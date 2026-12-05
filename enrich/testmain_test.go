package enrich

import (
	"os"
	"testing"

	"github.com/zapstiko/artex/db"
)

func TestMain(m *testing.M) {
	db.SuffixTestDatabase("enrich")
	os.Exit(m.Run())
}
