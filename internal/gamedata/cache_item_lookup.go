// Open-sourced by BaoLT

// Item template lookup by display name. Names are compared case-insensitively
// after collapsing whitespace; when several templates share a name the lowest
// id wins so the result is stable across loads.
package gamedata

import (
	"strings"

	"mcgame-server/internal/gamedata/models"
)

func normalizeItemLookupName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

func (c *Cache) FindItemByName(name string) *models.ItemTemplateTemplate {
	target := normalizeItemLookupName(name)
	if target == "" {
		return nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	var matched *models.ItemTemplateTemplate
	for _, item := range c.items {
		if item == nil || normalizeItemLookupName(item.Name) != target {
			continue
		}
		if matched == nil || item.ID < matched.ID {
			matched = item
		}
	}
	return matched
}

func (m *Manager) FindItemByName(name string) *models.ItemTemplateTemplate {
	return m.cache.FindItemByName(name)
}
