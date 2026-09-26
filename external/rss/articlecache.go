package rss

import "sync"

type ArticleCache struct {
	dataMu sync.RWMutex
	failMu sync.RWMutex

	data          map[string][]Article
	fails         map[string]uint16
	previousFails map[string]uint16
}

func NewArticleCache() *ArticleCache {
	return &ArticleCache{
		data:          make(map[string][]Article),
		fails:         make(map[string]uint16),
		previousFails: make(map[string]uint16),
	}
}

func (c *ArticleCache) Append(key string, article Article) {
	c.dataMu.Lock()
	defer c.dataMu.Unlock()

	c.data[key] = append(c.data[key], article)
}

func (c *ArticleCache) SetTimestamp(key string, articles []Article) {
	c.dataMu.Lock()
	defer c.dataMu.Unlock()

	c.data[key] = articles
}

func (c *ArticleCache) GetTimestamp(key string) ([]Article, bool) {
	c.dataMu.RLock()
	defer c.dataMu.RUnlock()

	articles, ok := c.data[key]
	return articles, ok
}

func (c *ArticleCache) SetFail(key string, count uint16) {
	c.failMu.Lock()
	defer c.failMu.Unlock()

	c.previousFails[key] = c.fails[key]
	c.fails[key] = count
}

func (c *ArticleCache) GetFail(key string) (uint16, bool) {
	c.failMu.RLock()
	defer c.failMu.RUnlock()

	count, ok := c.fails[key]
	return count, ok
}

func (c *ArticleCache) GetPreviousFail(key string) (uint16, bool) {
	c.failMu.RLock()
	defer c.failMu.RUnlock()

	count, ok := c.previousFails[key]
	return count, ok
}
