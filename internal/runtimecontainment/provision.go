package runtimecontainment

import (
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

// ValidateDescriptorFile verifies that an opened descriptor is a private
// regular file with no hardlink alias in candidate storage.
func ValidateDescriptorFile(file *os.File) error {
	if file == nil {
		return errInvalidDescriptor
	}
	return validateDescriptorFile(file)
}

// Provision creates an empty containment ledger for one new domain in an
// administrator-prepared directory. Store the returned descriptor separately
// in trusted deployment configuration before starting Control Service.
func Provision(root string) (LocalConfig, error) {
	if !filepath.IsAbs(root) {
		return LocalConfig{}, errInvalidDescriptor
	}
	root = filepath.Clean(root)
	canonical, physical, err := inspectRoot(root)
	if err != nil {
		return LocalConfig{}, err
	}
	scope, err := inspectExecutionScope()
	if err != nil {
		return LocalConfig{}, err
	}
	domainID, err := newGeneration()
	if err != nil {
		return LocalConfig{}, err
	}
	authorityID, err := newGeneration()
	if err != nil {
		return LocalConfig{}, err
	}
	domain := Domain{value: domainID.value}
	config := LocalConfig{
		ExpectedDomain:               domain.text(),
		RootDir:                      root,
		ExpectedCanonicalRoot:        canonical,
		ExpectedPhysicalRootIdentity: physical,
		StorageAuthorityID:           Domain{value: authorityID.value}.text(),
		ExpectedExecutionScope:       scope,
	}
	d, valid := parseDescriptor(domain, config)
	if !valid {
		return LocalConfig{}, errInvalidDescriptor
	}
	path := ledgerPath(root, domain)
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
		return LocalConfig{}, err
	}
	if err := createProvisionedLedger(path, domain, d); err != nil {
		return LocalConfig{}, err
	}
	db, err := openExistingProvisioned(domain, d)
	if db != nil {
		closeErr := db.Close()
		if err == nil {
			err = closeErr
		}
	}
	if err != nil {
		return LocalConfig{}, err
	}
	return config, nil
}

func createProvisionedLedger(path string, domain Domain, d descriptor) error {
	var fileIdentity string
	options := &bolt.Options{
		OpenFile: func(name string, _ int, _ os.FileMode) (*os.File, error) {
			file, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				return nil, err
			}
			_, fileIdentity, err = inspectFile(file)
			if err != nil {
				_ = file.Close()
				return nil, err
			}
			return file, nil
		},
	}
	db, err := bolt.Open(path, 0o600, options)
	if err != nil {
		return err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		anchor, err := tx.CreateBucket(anchorBucket)
		if err != nil {
			return err
		}
		if _, err := tx.CreateBucket(generationBucket); err != nil {
			return err
		}
		if _, err := tx.CreateBucket(stateBucket); err != nil {
			return err
		}
		for key, value := range map[string][]byte{
			string(domainKey):           domain.value[:],
			string(storageAuthorityKey): d.storageAuthority[:],
			string(canonicalRootKey):    []byte(d.canonicalRoot),
			string(physicalRootKey):     []byte(d.physicalRoot),
			string(ledgerIdentityKey):   []byte(fileIdentity),
		} {
			if err := anchor.Put([]byte(key), value); err != nil {
				return err
			}
		}
		return nil
	})
	closeErr := db.Close()
	if err != nil {
		return err
	}
	return closeErr
}
