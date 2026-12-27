//go:build js

package bbolt

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestJSMappingFollowsWrites checks that the emulated mapping equals the file after
// commits, also without a sync, since readers see only the mapping.
func TestJSMappingFollowsWrites(t *testing.T) {
	for _, noSync := range []bool{false, true} {
		t.Run(fmt.Sprintf("noSync=%v", noSync), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "db")
			db, err := Open(path, 0o600, &Options{NoSync: noSync})
			require.NoError(t, err)
			for i := range 300 {
				require.NoError(t, db.Update(func(tx *Tx) error {
					b, err := tx.CreateBucketIfNotExists([]byte("b"))
					if err != nil {
						return err
					}
					if i%3 == 2 {
						if err := b.Delete([]byte(fmt.Sprintf("k%04d", i-1))); err != nil {
							return err
						}
					}
					return b.Put([]byte(fmt.Sprintf("k%04d", i)), make([]byte, 700))
				}))
			}
			file, err := os.ReadFile(path)
			require.NoError(t, err)
			require.LessOrEqual(t, len(file), len(db.dataref))
			require.Equal(t, file, db.dataref[:len(file)])
			require.NoError(t, db.View(func(tx *Tx) error {
				for err := range tx.Check() {
					return err
				}
				require.Equal(t, 200, tx.Bucket([]byte("b")).Stats().KeyN)
				return nil
			}))
			require.NoError(t, db.Close())
		})
	}
}

func BenchmarkJSCommit(b *testing.B) {
	db, err := Open(filepath.Join(b.TempDir(), "db"), 0o600, nil)
	require.NoError(b, err)
	require.NoError(b, db.Update(func(tx *Tx) error {
		bk, err := tx.CreateBucket([]byte("b"))
		for i := 0; err == nil && i < 4000; i++ {
			err = bk.Put([]byte(fmt.Sprintf("k%06d", i)), make([]byte, 1000))
		}
		return err
	}))
	for b.Loop() {
		require.NoError(b, db.Update(func(tx *Tx) error { return tx.Bucket([]byte("b")).Put([]byte("x"), []byte("y")) }))
	}
}
