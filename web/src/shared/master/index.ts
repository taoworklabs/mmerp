// Master-data UI every area may use: partner identity, partner and item pickers. Calls only the core API.
export { masterKeys, usePartner } from './keys'
export { canEditPartner, PartnerFields, partnerBody, partnerValues, type PartnerValues } from './PartnerFields'
export { PartnerPicker } from './PartnerPicker'
export { useVatRates } from './vat'
export { useIdentityFields } from './identityFields'
