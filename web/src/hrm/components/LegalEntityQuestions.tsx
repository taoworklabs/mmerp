import { Button, Stack, Text } from '@mmerp/ui'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type LegalEntityAnswer, type LegalEntityAnswers, type LegalEntityQuestion } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { formatDate, formatDateTime, formatMonthShort } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DateField, Form, FormActions, MonthField, SelectField, TextField } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { notifySuccess } from '@/shared/ui/notify'
import { FormModal } from '@/shared/ui/page'
import { QueryView } from '@/shared/ui/QueryView'
import { Section } from '@/shared/ui/Section'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { usePolicyChanged } from '../hooks/usePolicy'
import { hrmKeys } from '../keys'
import { EntityMonths } from './EntityMonths'

const month = (day: string) => formatMonthShort(day.slice(0, 7))

// LegalEntityQuestions: what a statutory value turns on for each legal entity and no data tells,
// with the answers given. The usual answer may be given for several at once.
export function LegalEntityQuestions() {
  const query = useQuery({ queryKey: hrmKeys.policy.questions(), queryFn: () => unwrap(api.GET('/hrm/policy/legal-entities')) })
  return (
    <QueryView query={query}>
      {(d) => (
        <>
          {d.questions.map((q) => (
            // Keyed by what is stored: ticks do not outlive the answers they led to.
            <QuestionSection key={JSON.stringify(q)} question={q} edit={d.allowed_actions.includes('answer')} />
          ))}
          {d.months.length > 0 && <EntityMonths entities={d.months} edit={d.allowed_actions.includes('answer')} />}
        </>
      )}
    </QueryView>
  )
}

function useAnswerText(q: LegalEntityQuestion) {
  const { t } = useTranslation()
  return {
    question: t(`hrm.question.${q.key}`, { defaultValue: q.key }),
    option: (id: string) => t(`hrm.question.${q.key}.${id}`, { defaultValue: id }),
    unserved: (a: LegalEntityAnswer) =>
      a.unserved_from &&
      (a.unserved_to
        ? t('hrm.question.unserved_to', { from: month(a.unserved_from), to: month(a.unserved_to) })
        : t('hrm.question.unserved', { from: month(a.unserved_from) })),
  }
}

function QuestionSection({ question: q, edit }: { question: LegalEntityQuestion; edit: boolean }) {
  const { t } = useTranslation()
  const me = useMe()
  const text = useAnswerText(q)
  const changed = usePolicyChanged()
  const [picked, setPicked] = useState(new Set<string | number>())
  const [answering, setAnswering] = useState<{ entities: LegalEntityAnswers[]; many: boolean } | null>(null)
  // Only those whose date is known already, and with no answer that stands.
  const disabled = new Set<string | number>(q.legal_entities.filter((e) => !e.known || e.answers.some((a) => !a.outdated)).map((e) => e.id))
  const columns: Column<LegalEntityAnswers>[] = [
    { key: 'name', header: t('hrm.question.legal_entity'), role: 'title', render: (e) => e.name },
    {
      key: 'status',
      header: t('hrm.policy.status'),
      role: 'status',
      kind: 'status',
      render: (e) =>
        e.answers.length === 0 ? (
          <StatusBadge tone="warning">{t('hrm.question.unconfirmed')}</StatusBadge>
        ) : e.answers[0]!.outdated ? (
          <StatusBadge tone="warning">{t('hrm.question.outdated')}</StatusBadge>
        ) : e.answers[0]!.unserved_from ? (
          <StatusBadge tone="danger">{t('hrm.question.held')}</StatusBadge>
        ) : (
          <Text size="sm" tone="dimmed">
            {t('hrm.question.confirmed')}
          </Text>
        ),
    },
    {
      key: 'answer',
      header: t('hrm.question.answer'),
      role: 'meta',
      render: (e) => {
        const a = e.answers[0]
        if (!a) return e.known ? '–' : <Text size="sm">{t('hrm.question.unknown')}</Text>
        return (
          <Stack gap="xs">
            <span>{text.option(a.option)}</span>
            {a.date && a.date_kind && (
              <Text size="sm" tone="dimmed">
                {t(`hrm.question.${a.date_kind}`)}: {formatDate(a.date)}
              </Text>
            )}
            {a.outdated && <Text size="sm">{t('hrm.question.outdated_hint')}</Text>}
            {a.unserved_from && (
              <Text size="sm" tone="danger">
                {text.unserved(a)}
              </Text>
            )}
          </Stack>
        )
      },
    },
    { key: 'from', header: t('hrm.question.from'), role: 'meta', render: (e) => (e.answers[0] ? month(e.answers[0].from) : '–') },
    { key: 'basis', header: t('hrm.question.answer_basis'), role: 'meta', render: (e) => e.answers[0]?.basis ?? '–' },
    {
      key: 'by',
      header: t('hrm.question.confirmed_by'),
      role: 'meta',
      render: (e) => (e.answers[0] ? t('hrm.question.by_at', { name: e.answers[0].confirmed_by, at: formatDateTime(e.answers[0].confirmed_at, me.timezone) }) : '–'),
    },
  ]
  // Someone else may have answered since: what is listed is read again either way.
  const close = () => {
    setAnswering(null)
    void changed()
  }
  const chosen = q.legal_entities.filter((e) => picked.has(e.id))
  return (
    <Section
      title={text.question}
      description={t('hrm.question.hint', { month: month(q.from), basis: q.basis })}
      actions={edit && chosen.length > 0 && <Button onClick={() => setAnswering({ entities: chosen, many: true })}>{t('hrm.question.confirm_many', { count: chosen.length })}</Button>}
    >
      <DataTable
        label={text.question}
        columns={columns}
        rows={q.legal_entities}
        rowKey={(e) => e.id}
        onRowClick={edit ? (e) => setAnswering({ entities: [e], many: false }) : undefined}
        selection={edit && q.legal_entities.some((e) => !disabled.has(e.id)) ? { selected: picked, onChange: setPicked, disabled } : undefined}
      />
      {answering && <AnswerModal question={q} legalEntities={answering.entities} many={answering.many} onClose={close} />}
    </Section>
  )
}

type AnswerForm = { option: string | null; date: string | null; from_month: string | null; basis: string }

// AnswerModal records an answer for one legal entity, or the usual one for several.
function AnswerModal({ question: q, legalEntities, many, onClose }: { question: LegalEntityQuestion; legalEntities: LegalEntityAnswers[]; many: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const changed = usePolicyChanged()
  const text = useAnswerText(q)
  const one = legalEntities[0]!
  const usual = q.options.find((o) => o.usual)
  const form = useForm<AnswerForm>({
    mode: 'onTouched',
    defaultValues: { option: many ? (usual?.id ?? null) : null, date: null, from_month: many ? null : one.open_from.slice(0, 7), basis: '' },
  })
  const option = q.options.find((o) => o.id === useWatch({ control: form.control, name: 'option' }))
  const asksDate = !many && option?.date && !(option.usual && one.known)
  async function save(v: AnswerForm) {
    await unwrap(
      api.POST('/hrm/policy/legal-entities/answers', {
        body: {
          key: q.key,
          legal_entities: legalEntities.map((e) => ({ id: e.id, replaces: e.last })),
          option: v.option!,
          date: asksDate ? v.date : null,
          from_month: many ? null : v.from_month,
          basis: v.basis.trim(),
        },
      }),
    )
    await changed()
    notifySuccess(t('hrm.question.saved'))
    onClose()
  }
  const earlier = many ? [] : one.answers
  return (
    <FormModal open wide title={many ? t('hrm.question.confirm_many', { count: legalEntities.length }) : t('hrm.question.confirm_for', { name: one.name })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        {many && <Text>{t('hrm.question.many_message', { names: legalEntities.map((e) => e.name).join(', ') })}</Text>}
        <SelectField name="option" label={text.question} required readOnly={many} data={q.options.map((o) => ({ value: o.id, label: text.option(o.id) }))} />
        {option?.unserved_from && <Notice tone="warning">{t('hrm.question.unserved_hint')}</Notice>}
        {asksDate && <DateField name="date" label={t(`hrm.question.${option.date!}`)} description={option.usual ? t('hrm.question.unknown') : undefined} required />}
        {!many && <MonthField name="from_month" label={t('hrm.question.from')} description={t('hrm.question.from_hint', { month: month(one.open_from) })} required />}
        <TextField name="basis" label={t('hrm.question.answer_basis')} description={t('hrm.question.basis_hint')} multiline required maxLength={500} />
        {earlier.length > 0 && (
          <Stack gap="xs">
            <Text size="sm" tone="dimmed">
              {t('hrm.question.earlier')}
            </Text>
            {earlier.map((a) => (
              <Text key={a.confirmed_at} size="sm">
                {month(a.from)}: {text.option(a.option)} · {a.basis}
              </Text>
            ))}
          </Stack>
        )}
        <FormActions submitLabel={t('hrm.question.confirm')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
