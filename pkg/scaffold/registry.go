package scaffold

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Handler defines the contract each project type handler must fulfill.
type Handler interface {
	Type() string
	Description() string
	PromptInteractive(opts *Options) error
	Scaffold(s *Scaffolder, baseDir string, opts Options) (map[string]string, error)
}

// HandlerInfo exposes metadata about a registered handler.
type HandlerInfo struct {
	Type        string
	Description string
}

var (
	registryMu      sync.RWMutex
	handlerRegistry = make(map[string]Handler)
	handlerAliases  = make(map[string]string)
)

// RegisterHandler registers a handler for discovery.
func RegisterHandler(h Handler) {
	registryMu.Lock()
	defer registryMu.Unlock()

	key := strings.ToLower(h.Type())
	handlerRegistry[key] = h
}

// RegisterHandlerAlias registers a shorthand that maps to a canonical handler type.
func RegisterHandlerAlias(alias, canonical string) {
	registryMu.Lock()
	defer registryMu.Unlock()

	handlerAliases[strings.ToLower(alias)] = strings.ToLower(canonical)
}

// HandlerInfos returns all registered handlers sorted by type.
func HandlerInfos() []HandlerInfo {
	registryMu.RLock()
	defer registryMu.RUnlock()

	infos := make([]HandlerInfo, 0, len(handlerRegistry))
	for key, h := range handlerRegistry {
		infos = append(infos, HandlerInfo{Type: key, Description: h.Description()})
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Type < infos[j].Type
	})
	return infos
}

// DefaultHandlerType returns a deterministic default handler type.
func DefaultHandlerType() (string, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()

	if len(handlerRegistry) == 0 {
		return "", fmt.Errorf("no handlers registered")
	}

	if _, ok := handlerRegistry["manifests"]; ok {
		return "manifests", nil
	}

	types := make([]string, 0, len(handlerRegistry))
	for key := range handlerRegistry {
		types = append(types, key)
	}
	sort.Strings(types)
	return types[0], nil
}

// ResolveHandlerType resolves the provided name to a canonical handler type.
func ResolveHandlerType(name string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		return "", nil
	}

	registryMu.RLock()
	defer registryMu.RUnlock()

	if _, ok := handlerRegistry[normalized]; ok {
		return normalized, nil
	}
	if canonical, ok := handlerAliases[normalized]; ok {
		if _, exists := handlerRegistry[canonical]; exists {
			return canonical, nil
		}
	}

	return "", fmt.Errorf("unknown project type: %s", name)
}

// GetHandler retrieves a handler by type.
func GetHandler(name string) (Handler, error) {
	if name == "" {
		return nil, fmt.Errorf("project type is required")
	}

	registryMu.RLock()
	handler, ok := handlerRegistry[strings.ToLower(name)]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("handler not registered: %s", name)
	}
	return handler, nil
}
