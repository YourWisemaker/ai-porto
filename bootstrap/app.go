package bootstrap

import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/foundation"
	"github.com/goravel/framework/http/limit"

	"goravel/app/facades"
	"goravel/config"
	"goravel/routes"
)

func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithRouting(func() {
			routes.Web()
			routes.Grpc()
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		WithCallback(func() {
			// Per-IP limit plus a global daily cap. The IP comes from X-Forwarded-For,
			// which clients can spoof, so the global cap is what bounds LLM spend.
			facades.RateLimiter().ForWithLimits("chat", func(ctx contractshttp.Context) []contractshttp.Limit {
				return []contractshttp.Limit{
					limit.PerMinute(10),
					limit.PerDay(500).By("global"),
				}
			})
		}).
		Create()
}
