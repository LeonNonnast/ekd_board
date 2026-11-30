package cached

import (
	"context"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

func (c *Client) ListInstallations(ctx context.Context, _ provider.Conditional) (provider.Installations, error) {
	v, err := c.request(ctx, "", "installations", provider.Query{}, 0, func(ctx context.Context, cond provider.Conditional) (any, provider.Meta, error) {
		v, e := c.upstream.ListInstallations(ctx, cond)
		return v, v.Meta, e
	})
	if err != nil {
		return provider.Installations{}, err
	}
	return v.(provider.Installations), nil
}
func (c *Client) KeyInfo(ctx context.Context, _ provider.Conditional) (provider.KeyInformation, error) {
	v, err := c.request(ctx, "", "keyinfo", provider.Query{}, 0, func(ctx context.Context, cond provider.Conditional) (any, provider.Meta, error) {
		v, e := c.upstream.KeyInfo(ctx, cond)
		return v, v.Meta, e
	})
	if err != nil {
		return provider.KeyInformation{}, err
	}
	return v.(provider.KeyInformation), nil
}
func (c *Client) Now(ctx context.Context, id string, _ provider.Conditional) (provider.Data, error) {
	v, err := c.request(ctx, id, "now", provider.Query{}, 2*time.Minute, func(ctx context.Context, cond provider.Conditional) (any, provider.Meta, error) {
		v, e := c.upstream.Now(ctx, id, cond)
		return v, v.Meta, e
	})
	if err != nil {
		return provider.Data{}, err
	}
	return v.(provider.Data), nil
}
func (c *Client) historyTTL(q provider.Query) (time.Duration, error) {
	if err := provider.Validate(q); err != nil {
		return 0, err
	}
	_, end, err := provider.Bounds(q)
	if err != nil {
		return 0, err
	}
	now := c.cache.now()
	if !end.After(now) {
		return c.access.Until.Sub(now), nil
	}
	return 5 * time.Minute, nil
}
func (c *Client) History(ctx context.Context, id string, q provider.Query, _ provider.Conditional) (provider.Data, error) {
	ttl, err := c.historyTTL(q)
	if err != nil {
		return provider.Data{}, err
	}
	v, err := c.request(ctx, id, "history", q, ttl, func(ctx context.Context, cond provider.Conditional) (any, provider.Meta, error) {
		v, e := c.upstream.History(ctx, id, q, cond)
		return v, v.Meta, e
	})
	if err != nil {
		return provider.Data{}, err
	}
	return v.(provider.Data), nil
}
func (c *Client) Totals(ctx context.Context, id string, q provider.Query, _ provider.Conditional) (provider.Data, error) {
	ttl, err := c.historyTTL(q)
	if err != nil {
		return provider.Data{}, err
	}
	v, err := c.request(ctx, id, "totals", q, ttl, func(ctx context.Context, cond provider.Conditional) (any, provider.Meta, error) {
		v, e := c.upstream.Totals(ctx, id, q, cond)
		return v, v.Meta, e
	})
	if err != nil {
		return provider.Data{}, err
	}
	return v.(provider.Data), nil
}
func meta(v any) provider.Meta {
	switch v := v.(type) {
	case provider.Data:
		return v.Meta
	case provider.Installations:
		return v.Meta
	case provider.KeyInformation:
		return v.Meta
	}
	return provider.Meta{}
}
func withMeta(v any, m provider.Meta) any {
	switch v := v.(type) {
	case provider.Data:
		v.Meta = m
		return v
	case provider.Installations:
		v.Meta = m
		return v
	case provider.KeyInformation:
		v.Meta = m
		return v
	}
	return nil
}
func clone(v any) any {
	switch v := v.(type) {
	case provider.Data:
		v.AvailableChannels = append([]provider.Channel(nil), v.AvailableChannels...)
		v.Series = append([]provider.Series(nil), v.Series...)
		for i := range v.Series {
			v.Series[i].Samples = append([]provider.Sample(nil), v.Series[i].Samples...)
			for j := range v.Series[i].Samples {
				s := &v.Series[i].Samples[j]
				if s.Value != nil {
					n := *s.Value
					s.Value = &n
				}
			}
		}
		return v
	case provider.Installations:
		v.Items = append([]provider.Installation(nil), v.Items...)
		return v
	case provider.KeyInformation:
		if v.ValidUntil != nil {
			t := *v.ValidUntil
			v.ValidUntil = &t
		}
		return v
	}
	return nil
}

// Conservative retained-size estimate includes struct/slice overhead and strings.
func sizeOf(v any) int {
	n := 256 + len(meta(v).ETag)
	switch v := v.(type) {
	case provider.Data:
		for _, ch := range v.AvailableChannels {
			n += 32 + len(ch)
		}
		for _, s := range v.Series {
			n += 128 + len(s.Channel) + len(s.Unit) + len(s.Quality)
			for _, sample := range s.Samples {
				n += 128 + len(sample.Quality)
			}
		}
	case provider.Installations:
		for _, i := range v.Items {
			n += 32 + len(i.ID)
		}
	}
	return n
}
