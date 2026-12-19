package i18n

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"sync"
)

// Fingerprint names the text this build ships. A cache that holds text
// resolved from it keys it by this, so a release with new or changed
// sentences never serves the last one's.
var Fingerprint = sync.OnceValue(func() string {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		sum.Write([]byte(path))
		sum.Write([]byte{0})
		sum.Write(data)
		sum.Write([]byte{0})
		return nil
	})
	if err != nil {
		panic("i18n: the shipped text cannot be read: " + err.Error())
	}

	return hex.EncodeToString(sum.Sum(nil))[:16]
})
