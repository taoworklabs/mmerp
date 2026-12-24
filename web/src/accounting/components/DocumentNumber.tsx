import { Anchor } from '@mmerp/ui'
import { Link } from 'react-router'
import { useRecordLink } from '@/shared/area'
import { docNumber } from '@/shared/master'

// DocumentNumber is the document behind a row of the books, of any area, linked for who may open it.
export function DocumentNumber({ docType, id, number }: { docType: string; id: number; number: string }) {
  const link = useRecordLink(docType, id)
  const shown = docNumber.as('reference').render({ id, code: number }, 'cell')
  return link ? <Anchor render={<Link to={link} />}>{shown}</Anchor> : shown
}
