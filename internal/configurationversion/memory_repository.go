package configurationversion

import (
	"errors"
	"math"
	"sort"
	"sync"
)

// MemoryConfigurationVersionRepository stores Configuration Versions in process memory.
type MemoryConfigurationVersionRepository struct {
	mu         sync.RWMutex
	versions   map[uint64]ConfigurationVersion
	nextID     uint64
	lastNumber map[uint64]uint32
}

// NewMemoryConfigurationVersionRepository creates an empty in-memory repository.
func NewMemoryConfigurationVersionRepository() *MemoryConfigurationVersionRepository {
	return &MemoryConfigurationVersionRepository{
		versions:   make(map[uint64]ConfigurationVersion),
		nextID:     1,
		lastNumber: make(map[uint64]uint32),
	}
}

// Create stores a Configuration Version and assigns its ID.
func (r *MemoryConfigurationVersionRepository) Create(version ConfigurationVersion) (ConfigurationVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	last := r.lastNumber[version.ConfigurationID]
	if version.Number == 0 {
		if last == math.MaxUint32 {
			return ConfigurationVersion{}, errors.New("configuration version number range exhausted")
		}
		version.Number = last + 1
	}
	r.lastNumber[version.ConfigurationID] = max(last, version.Number)
	version.ID = r.nextID
	r.nextID++
	stored := cloneConfigurationVersion(version)
	r.versions[version.ID] = stored
	return cloneConfigurationVersion(stored), nil
}

// Get returns a Configuration Version by ID.
func (r *MemoryConfigurationVersionRepository) Get(id uint64) (ConfigurationVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	version, exists := r.versions[id]
	if !exists {
		return ConfigurationVersion{}, ErrConfigurationVersionNotFound
	}
	return cloneConfigurationVersion(version), nil
}

// GetForConfiguration returns the Version only if it belongs to its requested Configuration.
func (r *MemoryConfigurationVersionRepository) GetForConfiguration(configurationID, id uint64) (ConfigurationVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	version, exists := r.versions[id]
	if !exists || version.ConfigurationID != configurationID {
		return ConfigurationVersion{}, ErrConfigurationVersionNotFound
	}
	return cloneConfigurationVersion(version), nil
}

// ListByConfiguration returns Configuration Versions ordered by Number.
func (r *MemoryConfigurationVersionRepository) ListByConfiguration(configurationID uint64) ([]ConfigurationVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	versions := make([]ConfigurationVersion, 0)
	for _, version := range r.versions {
		if version.ConfigurationID == configurationID {
			versions = append(versions, cloneConfigurationVersion(version))
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Number < versions[j].Number
	})
	return versions, nil
}

// Update replaces an existing Configuration Version.
func (r *MemoryConfigurationVersionRepository) Update(version ConfigurationVersion) (ConfigurationVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.versions[version.ID]; !exists {
		return ConfigurationVersion{}, ErrConfigurationVersionNotFound
	}
	stored := cloneConfigurationVersion(version)
	r.versions[version.ID] = stored
	return cloneConfigurationVersion(stored), nil
}

// UpdateBatch atomically replaces existing Configuration Versions.
func (r *MemoryConfigurationVersionRepository) UpdateBatch(versions []ConfigurationVersion) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, version := range versions {
		if _, exists := r.versions[version.ID]; !exists {
			return ErrConfigurationVersionNotFound
		}
	}
	for _, version := range versions {
		r.versions[version.ID] = cloneConfigurationVersion(version)
	}
	return nil
}

// Delete removes a Configuration Version by ID.
func (r *MemoryConfigurationVersionRepository) Delete(id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.versions[id]; !exists {
		return ErrConfigurationVersionNotFound
	}
	delete(r.versions, id)
	return nil
}

// GetPublished returns the Published Version of a Configuration.
func (r *MemoryConfigurationVersionRepository) GetPublished(configurationID uint64) (ConfigurationVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, version := range r.versions {
		if version.ConfigurationID == configurationID && version.State == Published {
			return cloneConfigurationVersion(version), nil
		}
	}
	return ConfigurationVersion{}, ErrConfigurationVersionNotFound
}

func cloneConfigurationVersion(version ConfigurationVersion) ConfigurationVersion {
	if version.Authentication.Providers != nil {
		version.Authentication = cloneAuthenticationSettings(version.Authentication)
	}
	version.Routing = cloneRoutingSettings(version.Routing)
	version.Handlers = CloneHandlerDefinitions(version.Handlers)
	return version
}
