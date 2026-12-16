import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { Text } from '../../primitives/typography/Text.tsx'
import styles from './KeyFacts.module.css'

export interface KeyFactsProps extends React.ComponentPropsWithRef<'dl'> {
  facts: [string, React.ReactNode][]
}

// KeyFacts is a record's few figures read first (tenure, the contract in force, leave left…), a strip
// under its page title: label over value, each as wide as it reads, two to a row on a phone.
export function KeyFacts({ facts, className, ...props }: KeyFactsProps) {
  return (
    <dl className={cx(styles.root, className)} {...props}>
      {facts.map(([label, value], index) => (
        <div key={index} className={styles.fact}>
          <Text size="xs" tone="dimmed" render={<dt />}>
            {label}
          </Text>
          <Text size="lg" weight={600} render={<dd />}>
            {value}
          </Text>
        </div>
      ))}
    </dl>
  )
}
