package hrm

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/riverqueue/river"

	"github.com/taoworklabs/mmerp/internal/platform"
)

func Module(s *Service) platform.Module {
	return platform.Module{
		Name:    "hrm",
		Product: "hrm",
		Routes:  func(api huma.API) { registerHandlers(api, s) },
		Workers: func(w *river.Workers) {
			platform.AddWorker(w, &payrollWorker{s: s})
			platform.AddWorker(w, &leaveAccrualWorker{s: s})
			platform.AddWorker(w, &placementWorker{s: s})
		},
		Periodic: periodic,
	}
}
