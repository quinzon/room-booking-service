package conference

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
)

var errUnavailable = errors.New("conference service unavailable")

type LinkProvider struct {
	mu    sync.Mutex
	links map[string]string
}

func NewLinkProvider() *LinkProvider {
	return &LinkProvider{
		links: make(map[string]string),
	}
}

func (p *LinkProvider) GetOrCreate(ctx context.Context, slotID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if link, ok := p.links[slotID]; ok {
		return link, nil
	}

	if rand.Intn(2) == 0 {
		return "", errUnavailable
	}

	link := fmt.Sprintf("https://conference.local/meetings/%s", slotID)
	p.links[slotID] = link

	return link, nil
}
