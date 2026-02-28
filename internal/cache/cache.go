package cache

import "fmt"

type Cache struct {
	store map[string]interface{}
}

func NewCache() *Cache {
	return &Cache{
		store: make(map[string]interface{}),
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.store[key] = value
}

func (c *Cache) Get(key string, f func() (interface{}, error)) (interface{}, bool) {
	value, exists := c.store[key]

	if !exists {
		var err error
		value, err = f()
		if err != nil {
			return nil, false
		}
		c.store[key] = value
	}

	return value, exists
}

func GetTyped[T any](c *Cache, key string, f func() (T, error)) (T, error) {
	var zero T
	value, exists := c.store[key]

	if !exists {
		val, err := f()
		if err != nil {
			return zero, err
		}
		c.store[key] = val
		return val, nil
	}

	typed, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("cache type assertion failed for key %q", key)
	}

	return typed, nil
}
