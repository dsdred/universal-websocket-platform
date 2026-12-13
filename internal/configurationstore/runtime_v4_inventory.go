package configurationstore

import (
	"crypto/sha256"
	"encoding/json"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
)

// nativeInventoryDigest binds native producer metadata and the complete
// underlying Runtime truth to the same committed storage cut.
func (r repository) nativeInventoryDigest(id runtimeconfigload.RuntimeInstanceID) ([sha256.Size]byte, error) {
	var zero [sha256.Size]byte
	base, err := legacyInventoryDigest(r.ctx, r.tx, id)
	if err != nil {
		return zero, err
	}
	provenance, err := r.nativeProvenanceDigest(id, "")
	if err != nil {
		return zero, err
	}
	var combined [2 * sha256.Size]byte
	copy(combined[:sha256.Size], base[:])
	copy(combined[sha256.Size:], provenance[:])
	return sha256.Sum256(combined[:]), nil
}

func (r repository) nativeProvenanceDigest(id runtimeconfigload.RuntimeInstanceID, excludeRelease string) ([sha256.Size]byte, error) {
	var zero [sha256.Size]byte
	h := sha256.New()
	encoder := json.NewEncoder(h)
	if err := encoder.Encode("uwp/v4-runtime-native-provenance/1"); err != nil {
		return zero, err
	}
	for _, section := range []struct {
		name, query    string
		filtersRelease bool
	}{
		{"command-origins", `SELECT CAST(operation AS BLOB), CAST(command_key AS BLOB), CAST(issuer_generation AS BLOB),
			CAST(issuer_incarnation AS BLOB), instance_revision FROM runtime_v4_command_origins WHERE instance_id=? ORDER BY operation, command_key`, false},
		{"command-results", `SELECT CAST(operation AS BLOB), CAST(command_key AS BLOB), CAST(issuer_generation AS BLOB),
			CAST(issuer_incarnation AS BLOB) FROM runtime_v4_command_results WHERE instance_id=? ORDER BY operation, command_key`, false},
		{"owner-origins", `SELECT CAST(attempt_id AS BLOB), CAST(operation AS BLOB), CAST(generation AS BLOB), before_revision,
			after_revision FROM runtime_v4_owner_origins WHERE instance_id=? ORDER BY after_revision`, false},
		{"imported-inventory", `SELECT fingerprint FROM runtime_legacy_inventory WHERE instance_id=?`, false},
		{"released-claims", `SELECT CAST(id AS BLOB), ordinal, CAST(creation_generation AS BLOB), CAST(issuer_incarnation AS BLOB),
			CAST(issuer_generation AS BLOB), revision, instance_revision, assessment, progress_inventory
			FROM runtime_recovery_claims WHERE instance_id=?1 AND id<>?2 AND stage='released' ORDER BY id`, true},
		{"release-records", `SELECT CAST(claim_id AS BLOB), claim_revision, instance_revision, CAST(release_generation AS BLOB)
			FROM runtime_recovery_releases WHERE instance_id=?1 AND claim_id<>?2 ORDER BY claim_id`, true},
		{"released-takeovers", `SELECT CAST(t.claim_id AS BLOB), t.prior_revision, CAST(t.prior_generation AS BLOB),
			CAST(t.prior_incarnation AS BLOB), t.new_revision, CAST(t.new_generation AS BLOB), CAST(t.new_incarnation AS BLOB)
			FROM runtime_recovery_takeovers t JOIN runtime_recovery_claims c
			ON c.instance_id=t.instance_id AND c.id=t.claim_id WHERE t.instance_id=?1 AND t.claim_id<>?2 AND c.stage='released'
			ORDER BY t.claim_id, t.new_revision`, true},
		{"recovered-native-results", `SELECT CAST(r.operation AS BLOB), CAST(r.command_key AS BLOB), CAST(r.claim_id AS BLOB)
			FROM runtime_v4_recovered_results r JOIN runtime_recovery_claims c ON c.instance_id=r.instance_id AND c.id=r.claim_id
			WHERE r.instance_id=?1 AND r.claim_id<>?2 AND c.stage='released' ORDER BY r.operation, r.command_key`, true},
	} {
		if err := encoder.Encode(section.name); err != nil {
			return zero, err
		}
		var parameters []any
		if section.filtersRelease {
			parameters = append(parameters, excludeRelease)
		}
		if err := hashInventoryRows(r.ctx, r.tx, id, section.query, encoder, parameters...); err != nil {
			return zero, err
		}
	}
	return [sha256.Size]byte(h.Sum(nil)), nil
}
