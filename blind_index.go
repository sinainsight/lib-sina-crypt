package sinacrypt

const (
	// BlindIndexSize is the output size of a blind index (HMAC-SHA256 = 32 bytes).
	BlindIndexSize = 32
)

// BlindIndexDeriveKey derives a 32-byte HMAC key for the named field from the
// internal key vector. The derivation is deterministic: same field_name always
// yields the same key. Different field names yield independent keys.
//
// Derivation: offset = SHA256("sina_blind_index:" + field_name) mod MAX_OFFSET
//
//	key    = vector[offset .. offset+32]
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func BlindIndexDeriveKey(fieldName string) ([]byte, error) {
	panic("sinacrypt: BlindIndexDeriveKey requires the lib_sina_crypt C library (cgo build)")
}

// BlindIndex computes an HMAC-SHA256 blind index for exact-match search.
// The key must be 32 bytes (from BlindIndexDeriveKey or external).
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func BlindIndex(key []byte, plaintext []byte) ([]byte, error) {
	panic("sinacrypt: BlindIndex requires the lib_sina_crypt C library (cgo build)")
}

// BlindIndexField derives the field key and computes the blind index in one call.
// Returns the hex-encoded HMAC-SHA256 (64 characters), suitable for database storage.
//
// Example:
//
//	idx, err := sinacrypt.BlindIndexField("nom", []byte("ROY"))
//	// idx = "401d414a..." (64 hex chars)
//	// Use in SQL: WHERE blind_index_nom = ?
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func BlindIndexField(fieldName string, plaintext []byte) (string, error) {
	panic("sinacrypt: BlindIndexField requires the lib_sina_crypt C library (cgo build)")
}

// NgramIndices computes N-gram (trigram) HMAC-SHA256 indices for partial search
// (LIKE '%substring%' queries on encrypted fields). UTF-8 aware.
//
// Returns a slice of hex-encoded HMACs, one per N-gram.
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func NgramIndices(key []byte, plaintext []byte, ngramSize int) ([]string, error) {
	panic("sinacrypt: NgramIndices requires the lib_sina_crypt C library (cgo build)")
}

// NgramIndicesField derives the field key and computes N-gram indices in one call.
//
// This is the documentation-only package. The full implementation requires
// the lib_sina_crypt C library linked via cgo. Contact SINAINSIGHT for
// licensing: contact@sinainsight.eu
func NgramIndicesField(fieldName string, plaintext []byte, ngramSize int) ([]string, error) {
	panic("sinacrypt: NgramIndicesField requires the lib_sina_crypt C library (cgo build)")
}
