package discover

import (
	"context"
	"log/slog"
	"net/netip"

	"github.com/brutusmcforce/opennox/lobby"

	"github.com/brutusmcforce/opennox/internal/version"
)

var (
	// LobbyServer is an address of the Nox lobby server used for discovery.
	LobbyServer = DefaultLobbyServer
)

const (
	// DefaultLobbyServer is the public lobby.
	DefaultLobbyServer = "https://nox.thunraz.se"
	// oldLobbyServer was the default before. Configs written by older versions have it saved,
	// so it means the current default.
	oldLobbyServer = "http://nox.nwca.xyz:8088"
)

// lobbyServer is the lobby to use.
func lobbyServer() string {
	if LobbyServer == "" || LobbyServer == oldLobbyServer {
		return DefaultLobbyServer
	}
	return LobbyServer
}

func newLobbyClient() *lobby.Client {
	cli := lobby.NewClient(lobbyServer())
	cli.SetUserAgent("OpenNox/" + version.Version())
	return cli
}

func init() {
	const backend = "lobby"
	RegisterBackend(backend, func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		if LobbyServer == "off" {
			return nil // lobby disabled: LAN only
		}
		cli := newLobbyClient()
		rooms, err := cli.ListGames(ctx)
		if err != nil {
			return err
		}
		for _, g := range rooms {
			log := log.With("addr", g.Address, "name", g.Name)
			ip, err := netip.ParseAddr(g.Address)
			if err != nil {
				log.Error("cannot parse address", "err", err)
				continue
			}
			g := g.Game
			log.Info("result")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- Server{
				IP:       ip,
				Source:   backend,
				Priority: priorityLobby,
				Game:     g,
			}:
			}
		}
		return nil
	})
}
