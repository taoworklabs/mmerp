package hrm

import (
	"github.com/danielgtaylor/huma/v2"
)

type selfServiceActionsOutput struct{ Body SelfServiceActions }

func registerHandlers(api huma.API, s *Service) {
	registerLeaveHandlers(api, s)
	registerShiftHandlers(api, s)
	registerShiftDayHandlers(api, s)
	registerPunchNetworkHandlers(api, s)
	registerPunchHandlers(api, s)
	registerPayrollHandlers(api, s)
	registerSetupHandlers(api, s)
	registerPayCalendarHandlers(api, s)
	registerPolicyHandlers(api, s)
	registerOvertimeHandlers(api, s)
	registerContractHandlers(api, s)
	registerTimesheetHandlers(api, s)
	registerEmployeeHandlers(api, s)
	registerJobTitleHandlers(api, s)
	registerMeHandlers(api, s)
	registerOverviewHandlers(api, s)
	registerTerminationHandlers(api, s)
	registerOpeningHandlers(api, s)
	registerTransferHandlers(api, s)
	registerPITAuthorisationHandlers(api, s)
}
