import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import styles from './CardColumns.module.css'

export interface CardColumnsCard {
  key: string
  // The column the card sits in from 64em; below it every card is in one column, in the order given.
  column: 'start' | 'end'
  content: React.ReactNode
}

export interface CardColumnsProps extends Omit<React.ComponentPropsWithRef<'div'>, 'children'> {
  cards: CardColumnsCard[]
}

// CardColumns lays a record's cards out in two columns whose last cards stretch, so both columns end
// on one line; one column below 64em, in the order the cards are given. Placement is fixed by the
// page, never measured at run time, so a card never jumps when another one grows. Cards all in one
// column take the whole width (a document's values, in its main column).
export function CardColumns({ cards, className, ...props }: CardColumnsProps) {
  const used = (['start', 'end'] as const).filter((column) => cards.some((card) => card.column === column))
  return (
    <div className={cx(styles.root, used.length < 2 && styles.single, className)} {...props}>
      {used.map((column) => (
        <div key={column} className={styles.column}>
          {cards.map(
            (card, index) =>
              card.column === column && (
                <div key={card.key} className={styles.cell} style={{ order: index }}>
                  {card.content}
                </div>
              ),
          )}
        </div>
      ))}
    </div>
  )
}
