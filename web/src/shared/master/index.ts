// Master-data UI every area may use: partner identity, partner and item pickers. Calls only the core API.
export { masterKeys, usePartner } from './keys'
export { useVatRates } from './vat'
export { canEditPartner, useIdentityFields } from './identityFields'
export { partnerOf, takenPartnerId, useNewPartnerRole, type NewPartnerRole } from './newPartner'
export { PartnerLink, PartnerRoles, usePartnerRoles } from './partnerRoles'
export { orgUnit, sharedNames } from './orgUnit'
export { docNumber, item, partner, warehouse } from './values'
