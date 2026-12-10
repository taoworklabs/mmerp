import { useDisclosure } from '../../hooks/useDisclosure.ts'
import { EyeIcon, EyeOffIcon } from '../../internal/icons.tsx'
import { ActionIcon } from './ActionIcon.tsx'
import { TextInput, type TextInputProps } from './TextInput.tsx'

export interface PasswordInputProps extends TextInputProps {
  visibilityLabels: { show: string; hide: string }
}

export function PasswordInput({ visibilityLabels, ...props }: PasswordInputProps) {
  const [visible, { toggle }] = useDisclosure(false)
  return (
    <TextInput
      {...props}
      type={visible ? 'text' : 'password'}
      rightSection={
        <ActionIcon
          variant="subtle"
          tone="neutral"
          size="xs"
          disabled={props.disabled}
          aria-label={visible ? visibilityLabels.hide : visibilityLabels.show}
          onClick={toggle}
        >
          {visible ? <EyeOffIcon /> : <EyeIcon />}
        </ActionIcon>
      }
    />
  )
}
