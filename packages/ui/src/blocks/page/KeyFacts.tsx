import { useRender } from '@base-ui/react/use-render'
import * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { ChevronRightIcon } from '../../internal/icons.tsx'
import { Text } from '../../primitives/typography/Text.tsx'
import styles from './KeyFacts.module.css'

export interface KeyFact {
  label: string
  value: React.ReactNode
  // The value's meaning when it calls for action: none, warning or danger.
  tone?: 'warning' | 'danger'
  // A link element (a router Link) to where the figure comes from; the whole tile opens it.
  link?: React.ReactElement
}

export interface KeyFactsProps extends React.ComponentPropsWithRef<'dl'> {
  facts: KeyFact[]
}

// KeyFacts is a record's few figures read first (what is left to receive, stock available, leave
// left), under its page title: a tile each, label over value, as wide as it reads, two to a row on
// a phone.
export function KeyFacts({ facts, className, ...props }: KeyFactsProps) {
  return (
    <dl className={cx(styles.root, className)} {...props}>
      {facts.map((f, index) => (
        <Fact key={index} fact={f} />
      ))}
    </dl>
  )
}

function Fact({ fact: { label, value, tone, link } }: { fact: KeyFact }) {
  const id = React.useId()
  return (
    <div className={styles.fact} data-link={link ? '' : undefined}>
      <Text id={id} size="xs" tone="dimmed" render={<dt />}>
        {label}
      </Text>
      <Text size="lg" weight={600} tone={tone} render={<dd />}>
        {link ? <FactLink link={link} label={id}>{value}</FactLink> : value}
      </Text>
      {link && <ChevronRightIcon className={styles.chevron} />}
    </div>
  )
}

// The link holds the value and stretches over the tile; the label names it to a screen reader.
function FactLink({ link, label, children }: { link: React.ReactElement; label: string; children: React.ReactNode }) {
  return useRender({ render: link, props: { className: styles.link, 'aria-describedby': label, children } })
}
