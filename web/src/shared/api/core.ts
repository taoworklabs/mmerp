// The core API as areas see it; areas import nothing else from shared/api.
import type { components, operations } from './schema.gen'

export { coreClient as api, unwrap } from './client'
export { ApiError } from './error'

export type Me = components['schemas']['Me']
export type ListSettings = components['schemas']['ListSettings']
export type OrgUnit = components['schemas']['OrgUnit']
export type OrgUnitInput = components['schemas']['OrgUnitInput']
export type User = components['schemas']['User']
export type LoginPolicy = components['schemas']['LoginPolicy']
export type Role = components['schemas']['Role']
export type Grant = components['schemas']['Grant']
export type InboxItem = components['schemas']['InboxItem']
export type SessionInfo = components['schemas']['SessionInfo']
export type Delegation = components['schemas']['Delegation']
export type ApprovalInstance = components['schemas']['Instance']
export type DocumentSubmission = components['schemas']['Submission']
export type TransitionResult = Pick<components['schemas']['TransitionOutputBody'], 'number' | 'status'>
export type ApprovalStep = components['schemas']['StepView']
export type ApprovalPlan = components['schemas']['Plan']
export type StepVoter = components['schemas']['StepVoter']
export type HistoryEntry = components['schemas']['HistoryEntry']
export type Attachment = components['schemas']['Attachment']
export type AttachmentList = components['schemas']['AttachmentList']
export type Discussion = components['schemas']['Discussion']
export type Notification = components['schemas']['Notification']
export type MailServer = components['schemas']['MailServer']
export type PrintTemplate = components['schemas']['PrintTemplate']
export type PrintTemplateBlocks = components['schemas']['PrintTemplateBlocks']
export type PeriodLock = components['schemas']['PeriodLock']
export type CodeSeries = components['schemas']['CodeSeries']
export type LegalEntitySetting = components['schemas']['LegalEntitySetting']
export type TypeRule = components['schemas']['TypeRule']
export type RuleInput = components['schemas']['RuleInput']
export type Flow = components['schemas']['Element'][]
export type FlowElement = components['schemas']['Element']
export type FlowCondition = components['schemas']['Expr']
export type Item = components['schemas']['Item']
export type ItemList = components['schemas']['ItemList']
export type ItemDetail = components['schemas']['ItemDetail']
export type ItemPatch = components['schemas']['ItemPatch']
export type ItemStock = components['schemas']['ItemStock']
export type ItemSort = NonNullable<NonNullable<operations['list-items']['parameters']['query']>['sort']>
export type Warehouse = components['schemas']['Warehouse']
export type WarehouseList = components['schemas']['WarehouseList']
export type WarehouseSort = NonNullable<NonNullable<operations['list-warehouses']['parameters']['query']>['sort']>
export type OnHandRow = components['schemas']['OnHandRow']
export type StockCardRow = components['schemas']['StockCardRow']
export type Adjustment = components['schemas']['Adjustment']
export type AdjustmentLine = components['schemas']['AdjustmentLine']
export type AdjustmentListItem = components['schemas']['AdjustmentListItem']
export type AdjustmentSort = NonNullable<NonNullable<operations['list-stock-adjustments']['parameters']['query']>['sort']>
export type StockItem = components['schemas']['StockItem']
export type Transfer = components['schemas']['Transfer']
export type TransferLine = components['schemas']['TransferLine']
export type TransferListItem = components['schemas']['TransferListItem']
export type TransferSort = NonNullable<NonNullable<operations['list-stock-transfers']['parameters']['query']>['sort']>
export type Stocktake = components['schemas']['Stocktake']
export type StocktakeLine = components['schemas']['StocktakeLine']
export type StocktakeLineOut = components['schemas']['StocktakeLineOut']
export type StocktakeListItem = components['schemas']['StocktakeListItem']
export type StocktakeSort = NonNullable<NonNullable<operations['list-stock-stocktakes']['parameters']['query']>['sort']>
export type Partner = components['schemas']['Partner']
export type PartnerRole = components['schemas']['PartnerRole']
export type PartnerIdentity = components['schemas']['PartnerFields']
// The identity as a page edits it; the version is the page's.
export type PartnerPatch = Omit<components['schemas']['PartnerPatch'], '$schema' | 'version'>
export type PartnerListItem = components['schemas']['PartnerListItem']
