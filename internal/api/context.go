package api

import (
	"context"
)

type Context struct {
	context.Context
}

func (c *Context) AddValue(key string, val any) {
	c.Context = context.WithValue(c.Context, key, val)
}
