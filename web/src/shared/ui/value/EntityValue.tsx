import type { ComponentType, PointerEvent, ReactNode } from 'react'
import { PersonAvatar } from '../avatar'
import { identify, shortCode } from './entity'
import type { EntityData, EntityRole, Identity, Place } from './types'
import { Unavailable } from './Unavailable'
import classes from './value.module.css'

// The type's own link, which knows who may open the record; it draws its children alone for the rest.
export type EntityLink = ComponentType<{ id: number; children: ReactNode }>

type Props = {
  value: EntityData
  place: Place
  role: EntityRole
  identity: Identity
  // A person leads with their avatar.
  nature?: 'person'
  link?: EntityLink
}

// EntityValue is a record named on a page. The role sets its mark, its link and how much it stands
// out; the identity only the order of name and code.
export function EntityValue({ value, place, role, identity, nature, link: Link }: Props) {
  const named = identify(value, identity, place, role)
  if (!named) return <Unavailable why="absent" />
  const { main, second } = named
  const quiet = role === 'metadata'
  const strong = role === 'primary' && place !== 'inline'
  const part = (p: typeof main, className: string) =>
    p.is === 'code' ? (
      <span className={`${classes.code} ${className}`} title={shortCode(p.text) === p.text ? undefined : p.text}>
        {place === 'detail' ? p.text : shortCode(p.text)}
      </span>
    ) : (
      <span className={`${classes.cut} ${className}`} onPointerEnter={titleWhenCut}>
        {p.text}
      </span>
    )
  const text = part(main, `${quiet ? classes.quiet : ''} ${strong ? classes.strong : ''}`)
  // A table's row has its own link; a primary record is already where its link would lead.
  const linked = Link && value.id !== undefined && place !== 'cell' && role !== 'primary'
  if (identity === 'name-only' && place !== 'inline' && !linked)
    // Nothing else tells it apart, so the name wraps rather than being cut.
    return (
      <span className={`${quiet ? classes.quiet : ''} ${strong ? classes.strong : ''}`}>
        {main.text}
        {value.qualifier && (
          <>
            {' '}
            <span className={classes.qualifier}>· {value.qualifier}</span>
          </>
        )}
      </span>
    )
  return (
    <span className={classes.entity} data-place={place} data-role={role} data-leads={main.is}>
      {nature === 'person' && !quiet && place !== 'inline' && <PersonAvatar name={value.name || main.text} size={24} />}
      {linked ? <Link id={value.id!}>{text}</Link> : text}
      {second && part(second, classes.quiet!)}
      {value.qualifier && <span className={`${classes.cut} ${classes.quiet}`}>· {value.qualifier}</span>}
    </span>
  )
}

// titleWhenCut shows a name whole on hover only when it is cut; widening the column does so by keyboard.
function titleWhenCut({ currentTarget: el }: PointerEvent<HTMLElement>) {
  if (el.scrollWidth > el.clientWidth) el.title = el.textContent ?? ''
  else el.removeAttribute('title')
}
