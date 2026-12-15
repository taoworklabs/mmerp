import { Button, PasswordInput, Stack, TextInput } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { AuthPage } from '@/shared/ui/page'

// SignIn copies the sign-in form, the one screen outside the app shell.
function SignIn() {
  return (
    <AuthPage title="Đăng nhập">
      <Stack gap="md">
        <TextInput label="Tên đăng nhập" autoComplete="off" required />
        <PasswordInput label="Mật khẩu" autoComplete="off" required visibilityLabels={{ show: 'Hiện mật khẩu', hide: 'Ẩn mật khẩu' }} />
        <Button>Đăng nhập</Button>
      </Stack>
    </AuthPage>
  )
}

const meta = {
  title: 'App/Templates/Auth',
  component: SignIn,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          'The frame for screens outside the app, before a session exists.',
          '**Use when** a screen outside the app shell, before there is a session: sign-in.',
          '**Avoid** when the user is signed in: every screen inside the app uses another template.',
          '**Built from** Button.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof SignIn>

export default meta
type Story = StoryObj<typeof meta>

export const SignInForm: Story = {}
