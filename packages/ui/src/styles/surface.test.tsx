import { page } from 'vitest/browser'
import { afterEach, describe, expect, it } from 'vitest'
import { render } from 'vitest-browser-react'
import { FormSection } from '../blocks/form/FormSection.tsx'
import { Panel } from '../blocks/page/Panel.tsx'
import { SectionStack } from '../blocks/page/SectionStack.tsx'
import { DataTable } from '../blocks/table/DataTable.tsx'
import { Paper } from '../primitives/layout/Paper.tsx'
import { Dialog } from '../primitives/overlay/Dialog.tsx'
import './index.css'

const theme = {
  '--mmerp-color-body': 'var(--mmerp-color-background-primary-subtler)',
  '--mmerp-color-card': 'var(--mmerp-color-background-success-subtler)',
  '--mmerp-color-section': 'var(--mmerp-color-background-warning-subtler)',
  '--mmerp-color-elevation-surface': 'var(--mmerp-color-background-danger-subtler)',
  '--mmerp-section-padding': '16px',
  '--mmerp-section-gap': '20px',
  '--mmerp-section-radius': '6px',
  '--mmerp-section-rule': 'none',
}
const root = document.documentElement
const fill = () => Object.entries(theme).forEach(([name, value]) => root.style.setProperty(name, value))
afterEach(() => Object.keys(theme).forEach((name) => root.style.removeProperty(name)))

const style = (id: string) => getComputedStyle(document.querySelector(`[data-testid="${id}"]`)!)

// The computed form of a colour token.
function color(name: string) {
  const probe = document.body.appendChild(document.createElement('i'))
  probe.style.backgroundColor = `var(--mmerp-color-${name})`
  const value = getComputedStyle(probe).backgroundColor
  probe.remove()
  return value
}

const labels = { actions: 'Thao tác', selectAll: 'Chọn tất cả', selectRow: 'Chọn dòng', resize: (name: string) => name }

const sections = (
  <SectionStack>
    <Panel plain title="Công việc" data-testid="first">a</Panel>
    <Panel plain title="Cá nhân" data-testid="second">b</Panel>
  </SectionStack>
)

describe('surfaces', () => {
  it('fills framed cards with the card colour', async () => {
    await page.viewport(1300, 900)
    fill()
    await render(
      <>
        <Paper withBorder data-testid="paper">a</Paper>
        <Panel title="Liên hệ" data-testid="panel">b</Panel>
        <DataTable label="Đơn hàng" data-testid="table" columns={[{ key: 'code', header: 'Mã', role: 'title', render: () => 'A1' }]} rows={[{}]} rowKey={() => '1'} labels={labels} />
      </>,
    )
    await expect.poll(() => document.querySelector('td[data-sticky]')).not.toBeNull()
    for (const id of ['paper', 'panel', 'table']) expect(style(id).backgroundColor, id).toBe(color('background-success-subtler'))
    expect(getComputedStyle(document.querySelector('td[data-sticky]')!).backgroundColor).toBe(color('background-success-subtler'))
  })

  it('turns flat sections into filled ones', async () => {
    fill()
    await render(
      <>
        {sections}
        <FormSection title="Chung" data-testid="form">c</FormSection>
      </>,
    )
    expect(style('first').backgroundColor).toBe(color('background-warning-subtler'))
    expect(style('first').paddingLeft).toBe('16px')
    expect(style('second').marginTop).toBe('20px')
    expect(style('second').borderTopStyle).toBe('none')
    expect(style('second').borderTopLeftRadius).toBe('6px')
    expect(style('form').backgroundColor).toBe(color('background-warning-subtler'))
    expect(style('form').paddingTop).toBe('24px')
  })

  it('keeps sections flat on the page without a theme', async () => {
    await render(<FormSection title="Chung" data-testid="form">c</FormSection>)
    expect(style('form').backgroundColor).toBe(color('body'))
    expect(style('form').paddingLeft).toBe('16px')
  })

  it('keeps sections flat inside a card and a dialog', async () => {
    fill()
    const { unmount } = await render(<Paper>{sections}</Paper>)
    expect(style('second').backgroundColor).toBe(color('background-success-subtler'))
    expect(style('second').paddingLeft).toBe('0px')
    expect(style('second').borderTopStyle).toBe('solid')
    await unmount()
    await render(<Dialog open onOpenChange={() => {}} title="Sửa" closeLabel="Đóng">{sections}</Dialog>)
    await expect.poll(() => document.querySelector('[data-testid="second"]')).not.toBeNull()
    expect(style('second').backgroundColor).toBe(color('background-danger-subtler'))
    expect(style('second').paddingLeft).toBe('0px')
  })
})
