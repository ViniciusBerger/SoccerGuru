package cache

import (
	"strings"
	"sync"
	"test/internal/chat"
	"time"
)

type CachedAIResponder struct {
	next  chat.AiResponder
	cache map[string]cachedItem
	ttl   time.Duration
	mutex sync.RWMutex
}

type cachedItem struct {
	response  chat.ChatResponse
	expiresAt time.Time
}

// constructor, return a pointer to data struct because copying snyc.RWMutex isnt safe
func NewCachedAIResponder(next chat.AiResponder, ttl time.Duration) *CachedAIResponder {
	return &CachedAIResponder{ // return the original memory address of CachedAIResponder not a copy
		next:  next,
		ttl:   ttl,
		cache: make(map[string]cachedItem),
	}
}

// inherit by system adaptor. ALL AIResponder must implement GenerateReply
func (c *CachedAIResponder) GenerateReply(message chat.ChatMessage) (chat.ChatResponse, error) {
	// normalize message to key
	key := normalizeToMapKey(message)
	// check response in cache before sending to model
	response, found := c.getFromCache(key)
	// if found return response and no error
	if found {
		return response, nil
	}

	// if not found check GeminiAiResponder.GenerateReply(). next abstracts concrete responder
	response, err := c.next.GenerateReply(message)
	if err != nil {
		// if error return empty response and error
		return chat.ChatResponse{}, err
	}

	// save new response in map
	c.storeInCache(key, response)
	return response, nil
}

// trim and lowercase message to apply key pattern
func normalizeToMapKey(message chat.ChatMessage) string {
	trimmed := strings.TrimSpace(message.Content)
	lowered := strings.ToLower(trimmed)
	words := strings.Fields(lowered)

	return strings.Join(words, " ")
}

// check cache for item
func (c *CachedAIResponder) getFromCache(key string) (chat.ChatResponse, bool) {
	// lock reading to find item in map and secure concurrency.
	c.mutex.RLock()
	response, found := c.cache[key]
	c.mutex.RUnlock() // unlock immediatly so we can read to check expiration

	//if not found return false
	if !found {
		return chat.ChatResponse{}, false
	}

	// if response is expired delete from cache
	if time.Now().After(response.expiresAt) {
		c.deleteFromCache(key)
		return chat.ChatResponse{}, false
	}

	return response.response, true
}

// add a new item to cache
func (c *CachedAIResponder) storeInCache(key string, response chat.ChatResponse) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Go syntax to add a new key/value on map
	c.cache[key] = cachedItem{
		response:  response,
		expiresAt: time.Now().Add(c.ttl),
	}
}

// delete an key/value from map
func (c *CachedAIResponder) deleteFromCache(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.cache, key)
}
