package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/middleware"

	"app/resources"
	"app/routes"
)

// trustedHosts is filled from the environment in containerDefaults.
var trustedHosts []string

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Views:     resources.Views,
		Configure: containerDefaults,
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.TrustHosts{Hosts: trustedHosts})
		},
	})
}

// containerDefaults lets the app run in a container with no settings:
//   - listen on every interface and on $PORT (8080 if unset)
//   - use a temporary APP_KEY when none is set
//   - answer the hosts in APP_URL, PRIMARY_DOMAIN and DEFAULT_SUBDOMAIN,
//     or any host when none of them is set
//
// SERVER_HOST, SERVER_PORT and APP_KEY from the environment or .env win.
func containerDefaults(cfg *config.Config, env *config.Env) {
	if _, ok := env.Lookup("SERVER_HOST"); !ok {
		cfg.Server.Host = "0.0.0.0"
	}
	if _, ok := env.Lookup("SERVER_PORT"); !ok {
		cfg.Server.Port = 8080
		if port, err := strconv.Atoi(env.String("PORT", "")); err == nil && port > 0 && port < 65536 {
			cfg.Server.Port = port
		}
	}
	if cfg.App.Key == "" {
		cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
		fmt.Fprintln(os.Stderr, "APP_KEY is not set; using a temporary key. Set APP_KEY so sessions survive a restart.")
	}

	trustedHosts = nil
	for _, name := range []string{"APP_URL", "PRIMARY_DOMAIN", "DEFAULT_SUBDOMAIN"} {
		value, ok := env.Lookup(name)
		if !ok {
			continue
		}
		if !strings.Contains(value, "://") {
			value = "https://" + value
		}
		if u, err := url.Parse(value); err == nil && u.Hostname() != "" {
			host := strings.ToLower(u.Hostname())
			trustedHosts = append(trustedHosts, host, "*."+host)
		}
	}
	if len(trustedHosts) == 0 {
		trustedHosts = []string{"*"}
	}
}
