package workflow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadersDoNotConsumeAnUnfinishedStorePublication(t *testing.T) {
	for _, marker := range []string{".lock", "engine.pending"} {
		t.Run(marker, func(t *testing.T) {
			e := openFixture(t)
			var err error
			if marker == ".lock" {
				err = os.Mkdir(filepath.Join(e.Root, marker), 0700)
			} else {
				err = os.WriteFile(filepath.Join(e.Root, marker), []byte("interrupted"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.Item("APP-10"); err == nil {
				t.Fatal("reader trusted an unfinished publication")
			}
			if _, err := os.Stat(filepath.Join(e.Root, marker)); err != nil {
				t.Fatal("reader removed interrupted state")
			}
		})
	}
}
