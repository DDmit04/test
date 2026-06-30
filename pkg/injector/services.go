package injector

import (
	"sync"
	"test/pkg/config"
	"test/pkg/services"
)

var (
	servicesInj *ServiceInjector
	ones        sync.Once
)

type ServiceInjector struct {
	orm    *OrmConnectionsInjector
	config config.ModuleConfig
}

func (s *ServiceInjector) Wallet() *services.WalletService {
	return services.NewWalletService(s.orm.connection)
}

func Services() *ServiceInjector {
	if servicesInj == nil {
		servicesInj = mustInitInjector()
	}
	return servicesInj
}

func mustInitInjector() *ServiceInjector {
	ones.Do(func() {
		servicesInj = &ServiceInjector{
			orm:    Orm(),
			config: *config.Config(),
		}
	})
	return servicesInj
}
