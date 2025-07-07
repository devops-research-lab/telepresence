package compose

import (
	"context"
	"net/netip"

	"github.com/telepresenceio/telepresence/v2/pkg/client/cli/connect"
	"github.com/telepresenceio/telepresence/v2/pkg/client/cli/daemon"
	"github.com/telepresenceio/telepresence/v2/pkg/types"
)

type Connection struct {
	context.Context
	proxies map[string]netip.Addr
}

func Connect(ctx context.Context, namespace string, es Engagements) (*Connection, error) {
	cr := daemon.GetRequest(ctx)
	cr = cr.Clone()
	if namespace != "default" {
		cr.KubeFlags["namespace"] = namespace
	}
	cr.Docker = true
	cr.Name = "trn-" + namespace

	ctx = daemon.WithRequest(ctx, cr)
	ctx, err := connect.EnsureUserDaemon(ctx, true)
	if err != nil {
		return nil, err
	}

	ctx, err = connect.EnsureSession(ctx, "compose", true)
	c := &Connection{Context: ctx}
	if err != nil {
		c.Disconnect()
		return nil, err
	}

	err = c.resolveProxies(es)
	if err != nil {
		c.Disconnect()
		return nil, err
	}
	return c, nil
}

func (c *Connection) resolveProxies(es Engagements) error {
	uc := daemon.GetSession(c)
	ns := uc.DaemonInfo().Namespace
	var proxies map[string]netip.Addr
	for _, e := range es {
		if e.Type == types.EngagementTypeProxy && e.Namespace == ns {
			ip, err := uc.Lookup(c, e.Name)
			if err != nil {
				return err
			}
			if proxies == nil {
				proxies = make(map[string]netip.Addr)
			}
			proxies[e.ComposeService] = ip
		}
	}
	c.proxies = proxies
	return nil
}

func (c *Connection) Disconnect() {
	connect.Disconnect(c)
}
