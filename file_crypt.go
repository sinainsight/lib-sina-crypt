package sinacrypt

import "time"

const (
	// FileCryptExt is the default extension appended to encrypted files.
	FileCryptExt = ".crypted"

	// FileCryptMaxSize is the maximum file size that can be encrypted (256 MB).
	FileCryptMaxSize = 256 * 1024 * 1024
)

// CryptFile encrypts a file using AES-256-GCM.
//
// The entire file is read, encrypted with the library's raw binary API
// (no replay protection, so the file can be decrypted any number of times),
// and written with a 10-byte header (magic "SINACRYPT" + version byte).
//
// If outputPath is empty, the output is written to inputPath + ".crypted".
// The encrypted file is created with 0600 permissions.
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func CryptFile(inputPath, outputPath string) error {
	panic("sinacrypt: CryptFile requires the lib_sina_crypt C library (cgo build)")
}

// DecryptFile decrypts a .crypted file produced by CryptFile.
//
// If outputPath is empty, the decrypted file is written to a tmpfs
// directory (/dev/shm/sina_crypt/ on Linux, /tmp/sina_crypt/ elsewhere)
// using the original filename (the input path with the ".crypted" suffix
// removed).
//
// When ttl > 0, a background thread automatically deletes the decrypted
// file after the specified duration. Pass 0 for no automatic cleanup.
//
// Returns the path where the decrypted file was actually written.
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func DecryptFile(inputPath, outputPath string, ttl time.Duration) (string, error) {
	panic("sinacrypt: DecryptFile requires the lib_sina_crypt C library (cgo build)")
}

// CancelFileCleanups cancels all pending TTL-based file cleanups scheduled
// by DecryptFile calls with a non-zero ttl.
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func CancelFileCleanups() {
	panic("sinacrypt: CancelFileCleanups requires the lib_sina_crypt C library (cgo build)")
}
