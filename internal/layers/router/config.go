package router

import "octovpn/internal/layers/site"

type RouterConfig struct {
	ID   uint32             `json:"id,omitempty"`             // The ID of the router, e.g., 1
	Name string             `json:"name,omitempty"`           // The name of the router, e.g., "MyRouter"
	Site []*site.SiteConfig `json:"site"` // The site configurations, e.g., [{"name": "Site1", "ip": "
}

func DefaultRouterTcpClientConfig() *RouterConfig {
	r := &RouterConfig{
		ID: 1,
		Name: "DefaultRouter", // Set a default name for the router
		Site: []*site.SiteConfig{
			site.DefaultSiteTransTcpClientConfig(),
		},
	}

	return r
}

func DefaultRouterTcpListenConfig() *RouterConfig {
	r := &RouterConfig{
		ID: 1,
		Name: "DefaultRouter", // Set a default name for the router
		Site: []*site.SiteConfig{
			site.DefaultSiteTransTcpListenConfig(),
		},
	}

	return r
}

func DefaultRouterTapConfig() *RouterConfig {
	r := &RouterConfig{
		ID: 1,
		Name: "DefaultRouterTap", // Set a default name for the router
		Site: []*site.SiteConfig{
			site.DefaultSiteTapConfig(),
		},
	}

	return r
}

func DefaultRouterTunConfig() *RouterConfig {
	r := &RouterConfig{
		ID: 1,
		Name: "DefaultRouterTun", // Set a default name for the router
		Site: []*site.SiteConfig{
			site.DefaultSiteTunConfig(),
		},
	}
	return r
}