package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
)

// ServersDiff describes the changes between a pair of sets of encoding objects: https://swagger.io/specification/#server-object
type ServersDiff struct {
	Added    []string        `json:"added,omitempty" yaml:"added,omitempty"`
	Deleted  []string        `json:"deleted,omitempty" yaml:"deleted,omitempty"`
	Modified ModifiedServers `json:"modified,omitempty" yaml:"modified,omitempty"`
}

// ModifiedServers is map of server names to their respective diffs
type ModifiedServers map[string]*ServerDiff

// Empty indicates whether a change was found in this element
func (diff *ServersDiff) Empty() bool {
	if diff == nil {
		return true
	}

	return len(diff.Added) == 0 &&
		len(diff.Deleted) == 0 &&
		len(diff.Modified) == 0
}

func newServersDiff() *ServersDiff {
	return &ServersDiff{
		Added:    []string{},
		Deleted:  []string{},
		Modified: ModifiedServers{},
	}
}

func getServersDiff(config *Config, pServers1, pServers2 *openapi3.Servers) *ServersDiff {
	if config.IsExcludeServers() {
		return nil
	}

	diff := getServersDiffInternal(config, pServers1, pServers2)

	if diff.Empty() {
		return nil
	}

	return diff
}

func getServersDiffInternal(config *Config, pServers1, pServers2 *openapi3.Servers) *ServersDiff {

	result := newServersDiff()

	servers1 := derefServers(pServers1)
	servers2 := derefServers(pServers2)

	revisionByURL := make(map[string]*openapi3.Server, len(servers2))
	for _, server := range servers2 {
		// The first occurrence wins, as in a linear lookup.
		if _, exists := revisionByURL[server.URL]; !exists {
			revisionByURL[server.URL] = server
		}
	}

	baseURLs := make(map[string]struct{}, len(servers1))
	for _, server1 := range servers1 {
		baseURLs[server1.URL] = struct{}{}
		if server2 := revisionByURL[server1.URL]; server2 != nil {
			diff, err := getServerDiff(config, server1, server2)
			if err != nil {
				return nil
			}
			if !diff.Empty() {
				result.Modified[server1.URL] = diff
			}
		} else {
			result.Deleted = append(result.Deleted, server1.URL)
		}
	}

	for _, server2 := range servers2 {
		if _, exists := baseURLs[server2.URL]; !exists {
			result.Added = append(result.Added, server2.URL)
		}
	}

	return result
}

func derefServers(servers *openapi3.Servers) openapi3.Servers {
	if servers == nil {
		return openapi3.Servers{}
	}

	return *servers
}

func (diff *ServersDiff) getSummary() *SummaryDetails {
	return &SummaryDetails{
		Added:    len(diff.Added),
		Deleted:  len(diff.Deleted),
		Modified: len(diff.Modified),
	}
}
